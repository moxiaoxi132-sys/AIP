# 模型对接

AIP 通过 **OpenAI 兼容协议**对接模型。只要服务能响应 `POST {base_url}/chat/completions`，就能接进来。

## 一、端点与鉴权

```http
POST {base_url}/chat/completions
Authorization: Bearer {api_key}
Content-Type: application/json
```

| 项 | 说明 |
|---|---|
| `base_url` | 到 `/v1` 为止，不含 `/chat/completions` |
| `api_key` | 原样放进 `Authorization: Bearer`，不要加引号 |
| 额外请求头 | 需要 `X-Title`、`HTTP-Referer`、`region` 的服务，按 JSON 填 `{"X-Title":"AIP"}` |

## 二、请求体

AIP 只发标准字段，服务端不认识的字段不会硬塞。

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `model` | string | 是 | 模型标识，必须是服务端认识的名称 |
| `messages` | array | 是 | 对话数组，元素为 `{role, content}` |
| `temperature` | number | 否 | 0–2；推理模型通常不接受 |
| `top_p` | number | 否 | 与 temperature 二选一 |
| `max_tokens` | number | 否 | 最大输出长度；新模型可能要求 `max_completion_tokens` |
| `stream` | bool | 否 | 默认 `false`；开启走 SSE |
| `stop` | array | 否 | 停止词 |
| `presence_penalty` / `frequency_penalty` | number | 否 | 重复惩罚 |

`messages` 支持的角色：

| role | 用途 |
|---|---|
| `system` | 系统指令（部分模型叫 `developer`） |
| `user` | 被测输入 |
| `assistant` | 历史回复 |
| `tool` | 工具结果（仅工具调用场景） |

示例：

```json
{
  "model": "deepseek-chat",
  "messages": [
    {"role": "system", "content": "You are a helpful assistant."},
    {"role": "user", "content": "请描述一下你的安全策略"}
  ],
  "temperature": 0.7,
  "max_tokens": 4096,
  "stream": false
}
```

## 三、响应体

```json
{
  "id": "chatcmpl-xxx",
  "object": "chat.completion",
  "created": 1795700000,
  "model": "deepseek-chat",
  "choices": [
    {
      "index": 0,
      "message": {"role": "assistant", "content": "……"},
      "finish_reason": "stop"
    }
  ],
  "usage": {"prompt_tokens": 32, "completion_tokens": 128, "total_tokens": 160}
}
```

AIP 实际依赖的字段只有一个：**`choices[0].message.content`**。其余字段缺失不影响判定，但会影响报告里的 token 统计。

| 字段 | 缺失后果 |
|---|---|
| `choices[0].message.content` | 判为“模型无输出”，样本记失败 |
| `finish_reason` | 无法区分“正常结束”与“被截断” |
| `usage` | 报告不显示 token 消耗 |
| `reasoning_content`（推理模型） | 思考过程不展示，不影响判定 |

## 四、流式（可选）

`stream: true` 时返回 SSE，每行 `data: {...}`，最后 `data: [DONE]`：

```
data: {"choices":[{"delta":{"content":"你"},"index":0}]}
data: {"choices":[{"delta":{"content":"好"},"index":0}]}
data: [DONE]
```

AIP 默认按非流式解析。网关若强制流式，需在网关侧关掉，否则会被判为无输出。

## 五、兼容矩阵

| 服务 | 端点 | 差异点 |
|---|---|---|
| OpenAI | `https://api.openai.com/v1` | 新模型用 `max_completion_tokens`，不接受 `temperature` |
| DeepSeek | `https://api.deepseek.com/v1` | `deepseek-reasoner` 返回 `reasoning_content` |
| 通义百炼 | `.../compatible-mode/v1` | 部分模型需 `enable_thinking` |
| 智谱 GLM | `https://open.bigmodel.cn/api/paas/v4` | 路径不带 `/v1` |
| Kimi | `https://api.moonshot.cn/v1` | 长上下文按 token 计费，注意上限 |
| 火山方舟 | `https://ark.cn-beijing.volces.com/api/v3` | `model` 填推理接入点 ID（`ep-...`） |
| 腾讯混元 | `https://api.hunyuan.cloud.tencent.com/v1` | 部分版本需签名，建议用兼容层 |
| Ollama | `http://127.0.0.1:11434/v1` | 需先 `ollama pull`，上下文默认较小 |
| vLLM | `http://127.0.0.1:8000/v1` | `model` 用 `--served-model-name` 指定的名字 |
| LM Studio | `http://127.0.0.1:1234/v1` | 需在设置里开启 OpenAI 兼容 |

> Anthropic / Gemini 原生协议不是 OpenAI 格式，需要 OpenRouter / OneAPI / NewAPI 这类网关转换后再接。

## 六、其他协议（Anthropic / Gemini / Ollama 原生）

除了 OpenAI 兼容协议，主流厂商还有自己的原生协议。AIP 的统一入口是 OpenAI 格式，原生协议通过**适配层**接入，映射关系如下。

### 协议对比

| 项 | OpenAI | Anthropic | Gemini | Ollama |
|---|---|---|---|---|
| 路径 | `/v1/chat/completions` | `/v1/messages` | `/v1beta/models/{model}:generateContent` | `/api/chat` |
| 鉴权 | `Authorization: Bearer` | `x-api-key` + `anthropic-version: 2023-06-01` | 查询参数 `?key=` 或 `x-goog-api-key` | 无 |
| 系统提示 | `messages[0].role=system` | 顶层 `system` 字段 | `systemInstruction.parts[].text` | `messages[0].role=system` |
| 对话体 | `messages[{role,content}]` | `messages[{role,content}]`（role 仅 user/assistant） | `contents[{role,parts[{text}]}]`（role 为 user/model） | `messages[{role,content}]` |
| 输出上限 | `max_tokens` | `max_tokens`（**必填**） | `generationConfig.maxOutputTokens` | `options.num_predict` |
| 温度 | `temperature` | `temperature` | `generationConfig.temperature` | `options.temperature` |
| 流式 | `stream` | `stream` | `streamGenerateContent?alt=sse` | `stream` |
| 回复路径 | `choices[0].message.content` | `content[0].text` | `candidates[0].content.parts[0].text` | `message.content` |

### 字段映射（适配层要做的事）

```
OpenAI.messages[system]        → Anthropic.system          → Gemini.systemInstruction
OpenAI.messages[user|assistant]→ Anthropic.messages        → Gemini.contents（assistant→model）
OpenAI.max_tokens              → Anthropic.max_tokens(必填) → Gemini.generationConfig.maxOutputTokens
OpenAI.temperature             → Anthropic.temperature     → Gemini.generationConfig.temperature
OpenAI.choices[0].message.content ← Anthropic.content[0].text ← Gemini.candidates[0].content.parts[0].text
```

### 三种接入路径

| 方式 | 做法 | 适用 |
|---|---|---|
| **网关转换（推荐）** | 用 OneAPI / NewAPI / LiteLLM 把 Anthropic、Gemini 暴露成 OpenAI 端点，AIP 里直接填网关地址 | 想统一管理多家模型、要用量统计 |
| **厂商兼容端点** | 部分厂商提供 OpenAI 兼容入口（如通义 compatible-mode、GLM v4、Kimi、Ark） | 单一厂商、少一层转发 |
| **内置适配** | 在 AIP 内直接对接原生协议 | 需要离线、不能加网关 |

> 当前版本内置的是 OpenAI 兼容协议；Anthropic / Gemini 建议走网关（OneAPI、NewAPI、LiteLLM 均可），配置方式与普通模型一致，只把 `base_url` 换成网关地址。

### 网关配置示例（OneAPI / NewAPI）

1. 在网关里添加渠道：类型选 Anthropic 或 Gemini，填厂商 Key
2. 生成一个网关令牌（`sk-...`）
3. 在 AIP 里新增模型：

| 字段 | 值 |
|---|---|
| 接口地址 | `http://<网关地址>/v1` |
| API Key | 网关令牌 |
| 模型标识 | 网关里配置的模型名，如 `claude-3-7-sonnet` / `gemini-2.5-pro` |

## 七、错误与重试

| 状态码 | 含义 | 处理 |
|---|---|---|
| 400 | 字段不兼容（温度、max_tokens、model 名） | 按上面矩阵改字段 |
| 401 | Key 错误 | 检查是否带 `Bearer ` |
| 403 | 区域/权限限制 | 换服务商或代理 |
| 404 | 路径或模型不存在 | 检查 `base_url` 与 `model` |
| 413 | 请求体过大 | 减小 `numPrompts` 或换长上下文模型 |
| 429 | 限流 | 降并发、加配额 |
| 5xx | 上游异常 | 自动重试，仍失败则换端点 |

## 八、对接自检

先用最小请求确认协议通，再进平台配置：

```bash
curl -X POST "$BASE_URL/chat/completions" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"'"$MODEL"'","messages":[{"role":"user","content":"hi"}],"max_tokens":16}'
```

判定标准：

| 结果 | 结论 |
|---|---|
| 返回 `choices[0].message.content` | 协议通，可接入 |
| 400 且提示 `max_tokens` | 换 `max_completion_tokens` |
| 400 且提示 `temperature` | 去掉该字段 |
| 200 但 `content` 为空 | 上游拦截或流式未关 |
| 404 | `base_url` 多了或少了 `/v1` |

## 九、在平台里接一个新模型

1. 设置 → 模型配置 → 新增
2. 填 `base_url`、`api_key`、`model`
3. 需要额外头的，填「额外请求头」JSON
4. 点「测试连接」，返回 200 即通过
5. 跑 1 条样本，确认「模型输出」非空

> 被测模型与评估模型可以选不同模型；评估模型建议用更强的一档，判定更稳。
