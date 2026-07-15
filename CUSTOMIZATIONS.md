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

### Actual Duration & Token Billing Recalculation
*   **Upstream `new-api` Limit**: Upstream has no binary video parser or token usage parsing for video generation tasks; it only bills based on static duration configurations or per-call pricing.
*   **Custom Logic**:
    1. **Unified Token Formula**: Implemented token-based billing as the single pricing standard across pre-consume and final settlement. The formula is: `Quota = (PromptTokens + (CompletionTokens + ThoughtTokens) * CompletionRatio) * ModelRatio * GroupRatio`.
    2. **Usage Token Path**: Directly parses `total_input_tokens`, `total_output_tokens`, and `total_thought_tokens` (billed at output rate) from the completed Interactions API response.
    3. **Fallback Duration-to-Token Path**: If token metadata is absent, we decode the base64 output video, parse the actual duration from the `mvhd` box using a custom binary parser, convert it to estimated completion tokens (at 5,792 tokens/sec), and calculate billing using the same token formula.
    4. **Prompt Token Persistence**: Persists the estimated prompt tokens count into `TaskBillingContext` at task creation, allowing the fallback path to access the exact prompt tokens count of the request instead of a generic default.
    5. **Pre-Consume Alignment**: Aligned pre-consume billing by using the token formula during task submission (duration multiplied by 5,792 tokens/sec), dividing the target quota by duration to match the standard pipeline. Tested with E2E integration tests to prevent regression.
