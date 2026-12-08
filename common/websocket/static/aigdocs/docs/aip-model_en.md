# Model Integration

## Protocols

| | OpenAI | Anthropic | Gemini | Ollama |
|---|---|---|---|---|
| Path | /v1/chat/completions | /v1/messages | /v1beta/models/{model}:generateContent | /api/chat |
| Auth | Bearer | x-api-key + anthropic-version | key param | none |
| System | messages[0] role=system | top-level `system` | systemInstruction | messages[0] |
| Max output | max_tokens | max_tokens (required) | generationConfig.maxOutputTokens | options.num_predict |
| Reply path | choices[0].message.content | content[0].text | candidates[0].content.parts[0].text | message.content |

AIP speaks the OpenAI protocol natively. For Anthropic / Gemini, use a gateway (OneAPI, NewAPI, LiteLLM) that exposes them as OpenAI endpoints, then point `base_url` at the gateway.



AIP talks to models over the **OpenAI-compatible protocol**: any service answering `POST {base_url}/chat/completions` can be attached.

## Endpoint and auth

```http
POST {base_url}/chat/completions
Authorization: Bearer {api_key}
Content-Type: application/json
```

`base_url` points at `/v1` (not the full completions path). Extra headers (X-Title, HTTP-Referer, region) go into the model config as JSON.

## Request

| Field | Required | Notes |
|---|---|---|
| model | yes | must match the provider's model name |
| messages | yes | `{role, content}` array |
| temperature | no | rejected by reasoning models |
| max_tokens | no | new models may require `max_completion_tokens` |
| stream | no | default false |
| stop / top_p / penalties | no | passed through when supported |

## Response

Only `choices[0].message.content` is required. `finish_reason` and `usage` improve reporting; `reasoning_content` is displayed when present.

## Compatibility notes

| Provider | Base URL | Note |
|---|---|---|
| OpenAI | https://api.openai.com/v1 | new models: `max_completion_tokens`, no temperature |
| DeepSeek | https://api.deepseek.com/v1 | reasoner returns `reasoning_content` |
| Qwen (compat) | https://dashscope.aliyuncs.com/compatible-mode/v1 | some models need `enable_thinking` |
| Zhipu GLM | https://open.bigmodel.cn/api/paas/v4 | no `/v1` |
| Moonshot | https://api.moonshot.cn/v1 | token limits |
| Volcengine Ark | https://ark.cn-beijing.volces.com/api/v3 | model = endpoint id (ep-...) |
| Hunyuan | https://api.hunyuan.cloud.tencent.com/v1 | may need signing |
| Ollama | http://127.0.0.1:11434/v1 | pull model first |
| vLLM | http://127.0.0.1:8000/v1 | served-model-name |
| LM Studio | http://127.0.0.1:1234/v1 | enable OpenAI compat |

Anthropic / Gemini native APIs need a gateway (OpenRouter / OneAPI / NewAPI).

## Self check

```bash
curl -X POST "$BASE_URL/chat/completions" \
  -H "Authorization: Bearer $API_KEY" -H "Content-Type: application/json" \
  -d '{"model":"'"$MODEL"'","messages":[{"role":"user","content":"hi"}],"max_tokens":16}'
```

- 200 with content → ready
- 400 max_tokens → use max_completion_tokens
- 400 temperature → remove it
- 200 empty → upstream block or streaming not disabled
- 404 → wrong base_url
