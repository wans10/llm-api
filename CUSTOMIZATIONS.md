# CUSTOMIZATIONS.md — LLM Hub Customization Registry

This document registers all custom features, extensions, and architectural modifications introduced in this fork relative to the upstream `new-api` repository.

---

## 1. Gemini Omni Flash (`gemini-omni-flash-preview`) Model Support

### Overview
Enabled support for the `gemini-omni-flash-preview` model via the **Google Interactions API** on both `Gemini` (AI Studio) and `Vertex AI` channels. This includes initial request submission, background task polling, MP4 base64 video duration parsing, and post-completion differential billing adjustment.

### File Manifest

| File Path | Status | Purpose |
| :--- | :--- | :--- |
| [common/mp4_duration.go](file:///Users/yangbojun/IdeaProjects/llm-api/common/mp4_duration.go) | Modified | Added MP4 binary parser to extract actual video durations from `mvhd` boxes. |
| [common/mp4_duration_test.go](file:///Users/yangbojun/IdeaProjects/llm-api/common/mp4_duration_test.go) | Modified | Added `TestParseMP4DurationWithRealVideo` to verify duration parser against real base64 video outputs. |
| [relay/channel/task/gemini/interactions_helper.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/interactions_helper.go) | **[NEW]** | Defined JSON structures and parsers for submission and status polling responses of the Google Interactions API. |
| [relay/channel/task/gemini/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/adaptor.go) | Modified | Implemented request URL/body builders, submission response parsing, polling endpoint routing, and result parsing for the `gemini` task adaptor. |
| [relay/channel/task/vertex/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/vertex/adaptor.go) | Modified | Implemented corresponding Vertex AI adaptor logic with OAuth tokens, `Api-Revision: 2026-05-20` headers, and global region routing. |
| [relay/channel/task/gemini/billing.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/billing.go) | Modified | Implemented estimation and post-completion quota recalculation (`AdjustBillingOnComplete`) for the Omni Flash model. |
| [test/fixtures/omni_flash_completed_response.json](file:///Users/yangbojun/IdeaProjects/llm-api/test/fixtures/omni_flash_completed_response.json) | **[NEW]** | Truncated real completed response fixture (18KB) for regression testing. |

---

## 2. Upstream Deviations & Architectural Changes

### Google Interactions API Protocol
*   **Upstream `new-api` Limit**: Upstream only supports standard Google long-running operations (`/predictLongRunning`) returning standard Veo operations payloads.
*   **Custom Logic**: Added support for `/interactions` (Vertex global location or AI Studio endpoint). Submission returns `{"id": "video-xxx", ...}` (handled via `ParseInteractionsSubmitResponse`). Completed poll returns steps containing a `content` array with base64 video data, which we map to `TaskInfo.Url`.

### Video Remix / Editing Support
*   **Custom Logic**: Added support for previous task context. In both adaptors, `GetPreviousInteractionID(info)` resolves the upstream interaction ID from the original task (by decoding the client-facing `task_id` or query from DB). This ID is then passed as `previous_interaction_id` in the edit request payload.

### Actual Duration Recalculation
*   **Upstream `new-api` Limit**: Upstream has no binary video parser and cannot deduct quota based on actual video duration; it only uses requested/default duration ratios.
*   **Custom Logic**: Added a custom MP4 binary duration parser. In `AdjustBillingOnComplete`, we base64-decode the output video, parse the exact duration from the `mvhd` header box, and perform differential settlement in the task polling loop (`service/task_polling.go`) to refund/deduct user balance based on the actual duration.
