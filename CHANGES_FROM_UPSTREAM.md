# main 分支相对 new-api 分支变更清单

本文件详细整理了 `main` 分支（LLM Hub 定制分支）相对于 `new-api` 分支（原始上游分支）的完整变更，旨在为未来的维护者和合并冲突排查人员提供清晰的代码导读。

---

## 一、总览

### 1. 总体改动规模
- **提交历史**: `main` 分支通过 1 次同步整合提交（`32a0a9e` "同步 llmhubteam/llm-hub 更新"）承载了所有定制功能开发。
- **文件变更统计**: 影响了 **128 个文件**，增加了 **34,857 行**，删除了 **23,935 行**（主要包含前端 React 依赖锁文件 `bun.lock` 的提交、多国语言 `json` 翻译项的自动同步更新、以及主页/计费界面的视觉样式重构）。

### 2. 变更文件按模块分类总览

| 模块 / 目录 | 变更类型 | 大致改动规模 | 涉及的核心文件 |
| :--- | :--- | :--- | :--- |
| **计费与分段定价** | 新增 / 修改 | ~800 行 | [segmented_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/segmented_ratio.go), [ratio_helpers.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/ratio_helpers.go), [price.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/helper/price.go), [text_quota.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/text_quota.go) |
| **后台倍率/排序管理** | 新增 / 修改 | ~600 行 | [segmented_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/segmented_ratio.go), [api-router.go](file:///Users/yangbojun/IdeaProjects/llm-api/router/api-router.go), [pricing.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/pricing.go) |
| **多模态与渠道任务** | 修改 | ~400 行 | [ali/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/ali/adaptor.go), [gemini/billing.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/billing.go), [sora/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/sora/adaptor.go) |
| **充值与多货币支付** | 修改 | ~250 行 | [topup.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/topup.go), [topup_stripe.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/topup_stripe.go), [topup.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/topup.go) |
| **模型限制与订阅计划** | 修改 | ~200 行 | [subscription.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/subscription.go), [subscription.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/subscription.go) |
| **系统配置与全局工具** | 修改 | ~100 行 | [model.go](file:///Users/yangbojun/IdeaProjects/llm-api/common/model.go), [system_setting_old.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/system_setting/system_setting_old.go) |
| **前端视觉与管理组件** | 新增 / 修改 | ~3000 行 | [index.css](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/index.css), [Home/index.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/pages/Home/index.jsx), [UnifiedRatioEditor.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/pages/Setting/Ratio/UnifiedRatioEditor.jsx), [Footer.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/components/layout/Footer.jsx) |
| **前端国际化翻译** | 自动更新 | 大量修改 | `web/src/i18n/locales/*.json` (各语言翻译的平铺键值同步) |

---

## 二、按模块详细说明

### 1. 计费核心与分段定价服务 (Pricing & Segmented Ratio)
- **变更文件**:
  - `[NEW]` [segmented_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/segmented_ratio.go)
  - `[NEW]` [ratio_helpers.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/ratio_helpers.go)
  - `[MODIFY]` [price.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/helper/price.go)
  - `[MODIFY]` [text_quota.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/text_quota.go)
  - `[MODIFY]` [quota.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/quota.go)
- **原始功能**: 负责根据固定模型倍率（`ModelRatio`）和固定补全倍率（`CompletionRatio`）对用户请求进行扣费与额度核算。
- **改动内容**:
  - 新增 `SegmentRule` 数据结构（包括 `InputMin/Max`、`OutputMin/Max` 范围与 `ModelRatio/CompletionRatio` 倍率）。
  - 在 `relay/helper/price.go` 预扣减时利用估计 Token 数调用 `EvaluateSegmentedRatio` 校验是否匹配分段计费规则，并设置 `UseSegmentedRatio = true`。
  - 在请求完成后的扣划结算阶段（`service/text_quota.go` 的 `calculateTextQuotaSummary` 以及 `service/quota.go` 的 `PostAudioConsumeQuota`），利用真实消耗的 Prompt/Completion Tokens，通过 `GetFinalRatios` 重新评估并计算最终扣费比例，防止预估 Token 与实际 Token 跨档时产生的计费误差。
- **业务目的**: 支持大模型在不同输入输出长度下的“阶梯式/分段定价”（例如：长文本上下文输入应用更低或更高的倍率），实现比原始上游更灵活的商业化定价。
- **合并冲突风险**: ⭐⭐⭐⭐⭐ (5星)
  - *冲突原因*: 侵入了系统最核心的额度消费（Pre-consume）和结算（Settlement）逻辑流程，当上游更新扣费规则或多模态结算代码时（例如支持新的 Thinking Tokens 或 Audio Tokens 细分结算），极其容易在该模块发生严重冲突。

### 2. 后台模型倍率/排序管理 API 与路由 (Admin Pricing & Ratio Config)
- **变更文件**:
  - `[NEW]` [segmented_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/segmented_ratio.go)
  - `[MODIFY]` [api-router.go](file:///Users/yangbojun/IdeaProjects/llm-api/router/api-router.go)
  - `[MODIFY]` [option.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/option.go)
  - `[MODIFY]` [pricing.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/pricing.go)
  - `[MODIFY]` [pricing.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/pricing.go)
- **原始功能**: 上游提供针对 `ModelRatio` 和 `ModelPrice` JSON 字符串的原始配置更新接口。价格广场只返回模型的固定价格和倍率。
- **改动内容**:
  - 路由中增设了 `/api/segmented_ratio` 接口组，支持管理员在前端进行分段倍率配置的导入、导出、获取、保存和删除操作（配置序列化保存到 `options` 表的 `SegmentedRatio` 字段中）。
  - `pricing.go` 获取价格广场列表时，除固定倍率外，还会自动检测并回填分段规则数组 (`SegmentedRules`) 以及当前模型绑定的上游通道列表 (`BoundChannels`，来自 [model_meta.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/model_meta.go))。
  - 在 `pricing.go` 中通过 Option 读取 `ModelSortOrder` JSON 数组并返回给前端，用以实现自定义模型排序。
- **业务目的**: 提供分段倍率与模型排序的后端持久化支撑，并为价格广场页提供更完整的信息维度（如：展示此模型在哪些可用渠道已启用）。
- **合并冲突风险**: ⭐⭐⭐ (3星)
  - *冲突原因*: 主要为独立的新增路由及控制器，但对 `model.Pricing` 结构体字段的扩展以及 `GetPricing` 的改动在合并上游对价格广场的更新时可能存在字段冲突。

### 3. 多模态与渠道任务适配器 (Multimodal & Video Tasks)
- **变更文件**:
  - `[MODIFY]` [ali/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/ali/adaptor.go)
  - `[MODIFY]` [gemini/billing.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/billing.go)
  - `[MODIFY]` [gemini/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/adaptor.go)
  - `[MODIFY]` [sora/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/sora/adaptor.go)
  - `[MODIFY]` [relay_adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/relay_adaptor.go)
  - `[MODIFY]` [relay_task.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/relay_task.go)
  - `[MODIFY]` [task_polling.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/task_polling.go)
- **原始功能**: 支持上游渠道（阿里、谷歌 Gemini、OpenAI Sora 等）视频/图像生成任务的参数转换、结算估算和异步轮询。
- **改动内容**:
  - **阿里 Wan2.7 协议**: 在 `ali/adaptor.go` 中新增 `AliMediaItem` 结构体，当模型属于 `wan2.7` 系列时，转换请求改用新版的 `media` 数组格式（支持 `first_frame` 等类型参数）而非旧版 img_url 字符串。
  - **谷歌 Veo 分辨率计费**: 在 `gemini/billing.go` 的 `VeoResolutionRatio` 函数中细化分辨率倍率（如 `veo-3.1-lite` 在 1080p 下返回 1.6 倍，`fast` 系列在 4k 下返回 3.0 倍）。并在 Gemini 和 Vertex 任务结果解析中，如遇 `RaiMediaFilteredCount > 0` 且无视频输出时，将任务标记为失败并捕获特定的 RAI 安全过滤原因。
  - **OpenRouter 兼容**: 在 `sora/adaptor.go` 中，对 OpenRouter 渠道返回的异步视频 data 进行兼容，直接读取 `unsigned_urls` 中的地址，且在 `relay_adaptor.go` 中允许将 OpenRouter 映射至 Sora 任务适配器。
  - **静态资源域动态重写**: 轮询得到的任务 Url 会在 `relay_task.go` 中通过 `rewriteProxyURL` 动态重写为主配置中的 `ApiServerAddress`，避免因迁移或多域名部署导致历史任务的代理链接失效。
- **业务目的**: 紧跟最新视频生成模型协议（Wan2.7 / Veo 3.1 Lite）的变化，增加多渠道兼容度，防止敏感视频被安全策略拦截时返回空白成功，保证合理扣费。
- **合并冲突风险**: ⭐⭐⭐⭐ (4星)
  - *冲突原因*: 渠道适配器代码演进较快，且国内/国外渠道的私有结构变化大，合并时需仔细比对阿里和谷歌适配器的结构体字段改动。

### 4. 充值管理与多货币支持 (Topup & Multi-Currency)
- **变更文件**:
  - `[MODIFY]` [topup.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/topup.go)
  - `[MODIFY]` [topup_stripe.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/topup_stripe.go)
  - `[MODIFY]` [topup.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/topup.go)
- **原始功能**: 充值仅支持基于后端固定配置（通常是美元 USD）进行金额划扣和 Quota 划算。
- **改动内容**:
  - 接口请求结构体 `StripePayRequest` 追加 `CurrencyType` 字段，允许前端显式传递付款货币类型（CNY / USD）。
  - 若为 `CNY` 人民币模式付款，调用 `convertCNYToUSD` 将人民币预设金额除以系统汇率（`operation_setting.Price`，即系统设置中的汇率兑换价）转换为折合美元，再提交给 Stripe (Checkout 数量) 或 Creem 通道。
  - 支付完成的回调入库阶段 (`Recharge` / `RechargeCreem` / `ManualCompleteTopUp`），针对 `CNY` 模式重新进行汇率精确换算后，将折合的美元按比率乘上 `QuotaPerUnit` 充入用户账户。
- **业务目的**: 彻底解决中转网关在人民币支付场景下的汇率换算与额度折算偏差，保障充值和入账额度的绝对一致。
- **合并冲突风险**: ⭐⭐⭐ (3星)
  - *冲突原因*: 修改了 Stripe 支付链接创建入参和回调入账公式。若上游调整了 Stripe SDK 版本或支付流程，这部分换算逻辑可能需要重新贴片。

### 5. 订阅限制及其他核心后端定制 (Subscription & Other backend logic)
- **变更文件**:
  - `[MODIFY]` [subscription.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/subscription.go)
  - `[MODIFY]` [subscription.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/subscription.go)
  - `[MODIFY]` [oauth.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/oauth.go)
  - `[MODIFY]` [user.go](file:///Users/yangbojun/IdeaProjects/llm-api/controller/user.go)
  - `[MODIFY]` [logger.go](file:///Users/yangbojun/IdeaProjects/llm-api/logger/logger.go)
- **改动说明**:
  - **订阅模型白名单限制**: 在 `SubscriptionPlan` 中新增了 `ModelLimitsEnabled` 和 `ModelLimits`（逗号分隔的模型名）。在预扣款阶段（`PreConsumeUserSubscription`），如果该订阅计划限制了可用模型且当前模型不在白名单中，程序将跳过此订阅。
  - **引流注册屏蔽 (Referral Affiliate Bypass)**: 在 `controller/oauth.go` (OAuth 登录创建用户) 和 `controller/user.go` (用户常规注册) 中，**强行注释/屏蔽了邀请码引流逻辑**，将 `inviterId` 强行重置为 `0`。这意味着引流注册返利已被废弃或临时停用。
  - **额度展示精度**: 在 `logger.go` 中，将 Quota 格式化输出精度由原来的 6 位小数 (`%.6f`) 修改为 2 位小数 (`%.2f`)，使财务/消费日志在 ¥/＄ 模式下显示更自然。

---

## 三、核心定制功能清单

### 1. 自定义模型 `claude-fable-5` 支持
本项目定制加入了 Anthropic 尚未公开或自定义命名的 `claude-fable-5`（以及 `claude-opus-4-8`）系列模型的全链路支持：
- **模型注册与声明**:
  - [claude/constants.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/claude/constants.go): `ModelList` 注册了 `claude-fable-5` 的全系规格（包含后缀 `-max`, `-xhigh`, `-high`, `-medium`, `-low`, `-thinking` 等不同推理档位）。
  - [vertex/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/vertex/adaptor.go) 和 [aws/constants.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/aws/constants.go): 分别将其映射至 Vertex 专属名称 `claude-fable-5` 与 AWS Bedrock 模型 ID `anthropic.claude-fable-5`，并允许 AWS 跨区域路由。
- **默认倍率配置**:
  - [model_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/model_ratio.go): 默认模型比例为 `2.5`。并在 `getHardcodedCompletionModelRatio` 中硬编码限定其补全倍率为 `5`。
  - [cache_ratio.go](file:///Users/yangbojun/IdeaProjects/llm-api/setting/ratio_setting/cache_ratio.go): 配置缓存命中比例为 `0.1`，创建缓存比例为 `1.25`。
- **路由分发与参数适配 (Claude 4.7+ 逻辑对齐)**:
  - [claude_handler.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/claude_handler.go) / [relay-claude.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/claude/relay-claude.go): 拦截并处理 `claude-fable-5` 的请求参数。由于该模型采用原生 Reasoning 设计，**如果请求中带有非默认的 `temperature`, `top_p`, `top_k` 会导致 upstream 直接返回 400 报错**。因此，适配逻辑强制将这些参数置为 `nil`，并将 Thinking Display 设为 `summarized`，开启 `adaptive` 思维模式。

### 2. web/default 前端主题排除与替换
本项目对前端的首页以及系统元数据展示进行了彻底定制，取代了上游极简、偏技术流的默认主题：
- **官网首页重构**:
  - 原始首页包含各种中转渠道列表和简单的定价引导。
  - 新版首页 ([Home/index.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/pages/Home/index.jsx)) 重新设计为 **“LLM Hub 人工智能集成平台”官网**，集成了科技感背景、动态渐变、请求/用户/模型三大数据卡片、一键复制 API Endpoint 组件、支持模型网格组件等。
- **全局布局与样式覆盖**:
  - [index.css](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/index.css) 写入了 1300+ 行自定义样式，覆盖了原本的 Semi UI 组件默认配色，全面向深色科技质感倾斜，并且在移动端菜单、侧边栏滚动条等做出了细致调整。
  - 页脚 ([Footer.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/components/layout/Footer.jsx)) 去除了原先指向 `newapi.pro` 帮助文档的超链接，替换为符合 LLM Hub 自身业务的版权声明和资源超链接，且在任何控制台内页（`/console`）隐去，减少干扰。
- **严密部署的搜索引擎 SEO**:
  - 在 [web/index.html](file:///Users/yangbojun/IdeaProjects/llm-api/web/index.html) 中，补充了面向中国开发者与聚合平台场景的大量 SEO Meta Keywords 与社交网络分享 OpenGraph/Twitter Card 信息，并植入了针对 Google/百度/必应等多平台的站长验证码，同时嵌入了规范的 schema.org JSON-LD 结构化标签，用以增强整站自然搜索权重。

### 3. 分段计费 (Segmented Pricing) 专项说明
分段计费是本项目中最为核心的商业化定制逻辑，主要部署在后台比率设置与额度消费链路中。
- **工作机制**:
  - 允许管理员配置一系列带有 `Priority`（优先级）的 `SegmentRule`。每条规则能限定 `[InputMin, InputMax]` 以及 `[OutputMin, OutputMax]` 两个区间的 Token 门槛。
  - 例如，配置规则：
    * 规则一：输入 0 ~ 100k，倍率模型为 1.0，补全为 3.0；
    * 规则二：输入 100k 以上，倍率模型为 0.7，补全为 2.1（长上下文打折优惠）。
- **计算逻辑流程**:
  ```mermaid
  graph TD
      A[客户端发起请求] --> B[ModelPriceHelper 读取 PriceData.UseSegmentedRatio]
      B --> C{是否匹配估算 Token 规则?}
      C -- 是 --> D[应用分段倍率并设置 UseSegmentedRatio = true]
      C -- 否 --> E[回退并使用标准 ModelRatio]
      D --> F[调用 upstream 进行 API 服务并流式响应]
      E --> F
      F --> G[接收最终实际生成的 Prompt/Completion Tokens]
      G --> H{UseSegmentedRatio 是否为 true?}
      H -- 是 --> I[使用实际 Token 再次调用 GetFinalRatios 评估区间]
      I --> J[确定最终 ModelRatio / CompletionRatio 进行额度结算]
      H -- 否 --> K[按标准倍率结算]
  ```
- **配置的持久化**:
  - 数据在后台被打包为 JSON 并调用 `model.UpdateOption("SegmentedRatio", jsonStr)` 保存至系统的选项表中，每次发生变化时都会自动刷新内存缓存以提高性能。

### 4. model/model_meta.go 定制部分与上游结构的差异
- **对比说明**:
  - 本项目中的 [model/model_meta.go](file:///Users/yangbojun/IdeaProjects/llm-api/model/model_meta.go) 与 `new-api` 分支完全一致。
  - 它在上游原本就扮演着定义 `Model` 数据库实体模型以及 `BoundChannel`（已绑定上游渠道）结构的角色。
  - 在 `main` 分支中，定制逻辑主要是**消费**了这一底层元数据能力：在 `model/pricing.go` 的 `updatePricing` 方法中，额外调用了 `GetBoundChannelsByModelsMap` 函数，为列表中的每个 `Pricing` 对象绑定并填充了 `BoundChannels`（在内存中临时回填，不存储在 DB 避免冗余）。
  - 这使得前端价格详情弹窗（[ModelDetailSideSheet.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/components/table/model-pricing/modal/ModelDetailSideSheet.jsx)）中，可以直接利用 [ModelBoundChannels.jsx](file:///Users/yangbojun/IdeaProjects/llm-api/web/src/components/table/model-pricing/modal/components/ModelBoundChannels.jsx) 可视化地呈现当前模型支持的可用上游通道类型（如 OpenAI, Anthropic, Gemini 等）。

---

## 四、后续合并建议

在未来从 `new-api` 上游分支拉取代码进行合并或同步时，请重点关注以下高风险模块：

### 1. 高风险模块清单与冲突分析

| 模块名称 / 文件 | 冲突可能性 | 风险详情 | 应对合并策略 |
| :--- | :---: | :--- | :--- |
| [relay/helper/price.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/helper/price.go) | 🔴 极高 | 上游可能在此重构配额估算与扣费对象（例如引入新的缓存模式或混合模态结算），在此处植入的分段计费拦截逻辑可能被完全覆盖。 | **手动三方合并**: 必须单独对齐 `ModelPriceHelper` 内部关于分段计费的条件分支，确保其始终在普通 `GetModelRatio` 之前执行。 |
| [service/text_quota.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/text_quota.go) 和 [quota.go](file:///Users/yangbojun/IdeaProjects/llm-api/service/quota.go) | 🔴 极高 | 结算部分经常随着上游增加新类型 Token（如 reasoning_tokens 或 cache_read_tokens）而重构，在此处植入的重算最终倍率逻辑容易冲突或失效。 | **提取适配层**: 建议后续重构时，将 `GetFinalRatios` 调用的结算重写抽取为独立的 Middleware 或统一结算 Hook 拦截器，减少对 `calculateTextQuotaSummary` 的直接侵入。 |
| [sora/adaptor.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/sora/adaptor.go) 和 [gemini/billing.go](file:///Users/yangbojun/IdeaProjects/llm-api/relay/channel/task/gemini/billing.go) | 🟡 中等 | 上游对 Vertex/Gemini 异步任务可能更新 API 适配结构或重构底层适配接口。 | 合并时检查 `ParseTaskResult` 中对 RAI 异常的捕获逻辑，以及 OpenRouter 针对 Sora 适配器的映射关系。 |
| `web/src/pages/Home/index.jsx` 与 `index.css` | 🟡 中等 | 视觉界面在上游通常变化不大，但如果上游对 layout bar 或全局布局做改动，定制的样式可能会有表现冲突（如组件移位）。 | **覆盖合并**: 在拉取合并时，保持对主页 React 代码和定制 CSS 的本地覆盖。 |

### 2. 开发者规避建议
1. **多使用分支特征注释**:
   - 目前定制代码中，已普遍在改动处增加了形如 `// --LLM Hub` 的代码标记注释。在合并时，可以使用 IDE 的搜索功能（全局搜 `LLM Hub`）过滤所有受主分支逻辑影响的代码，逐一核验。
2. **抽象出分段计费模块**:
   - 考虑在 `ratio_setting` 下增加更通用的计费上下文接口，在 `price.go` 阶段计算好倍率并绑定在 `RelayInfo` 中传送至结算，而不是在 `text_quota.go` 里侵入式直接修改 `summary` 的属性。这样可以降低合并时的代码碎片率。
3. **保持引流注册屏蔽的可控性**:
   - 目前硬编码 `inviterId = 0` 会影响引流功能，后续如果打算重新启用引流，需要将这部分硬编码改写为后台系统配置开关控制，而不是直接注释代码。
