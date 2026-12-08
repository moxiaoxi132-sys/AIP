# Environment Setup

AIP ships in two forms:

| Form | Contents | What you do |
|---|---|---|
| **Full** | Bundled Python runtime, engine deps, model profile | Unzip and run |
| **Slim** | App + UI only, no runtime | Follow this page, or hand the prompt below to an AI |

## Requirements

- Windows 10/11 x64
- Python 3.10–3.12 (slim build)
- uv >= 0.5 (slim build)
- An OpenAI-compatible model endpoint
- Port 8088 free

The app itself is a single static binary: no Go or Node install needed.

## Manual setup

```powershell
pip install uv
uv --version

cd <install dir>\AIP-Engine
uv sync

setx AIG_UV_BIN "C:\path\to\uv.exe"

.\aip-web.exe webserver
.\aip-agent.exe -server 127.0.0.1:8088
```

Then open `http://127.0.0.1:8088/` and configure the model under Settings.

AIP speaks the OpenAI-compatible protocol (`/v1/chat/completions`). Common endpoints:

| Provider | Base URL | Model example |
|---|---|---|
| DeepSeek | https://api.deepseek.com/v1 | deepseek-chat |
| Alibaba Qwen (compat) | https://dashscope.aliyuncs.com/compatible-mode/v1 | qwen-plus |
| Zhipu GLM | https://open.bigmodel.cn/api/paas/v4 | glm-4-plus |
| Moonshot Kimi | https://api.moonshot.cn/v1 | moonshot-v1-8k |
| Volcengine Ark | https://ark.cn-beijing.volces.com/api/v3 | endpoint id (ep-...) |
| Tencent Hunyuan | https://api.hunyuan.cloud.tencent.com/v1 | hunyuan-turbo |
| SiliconFlow | https://api.siliconflow.cn/v1 | deepseek-ai/DeepSeek-V3 |
| OpenAI | https://api.openai.com/v1 | gpt-4o |
| OpenRouter | https://openrouter.ai/api/v1 | openai/gpt-4o |
| Ollama | http://127.0.0.1:11434/v1 | local model name |
| LM Studio | http://127.0.0.1:1234/v1 | local model name |
| vLLM | http://127.0.0.1:8000/v1 | served model name |

Notes: native Anthropic / Gemini APIs are not compatible; route them through OpenRouter / OneAPI / NewAPI. The tested model and the judge model can be configured separately.

## Verify

| Check | Expected |
|---|---|
| GET / | 200 |
| /api/v1/knowledge/attacks | total = 243 |
| /api/v1/knowledge/evaluations | 20 items |
| Agent status in UI | online |
| Run 1 sample | model output + evaluation basis |

## Common failures

| Error | Fix |
|---|---|
| `unable to locate uv` | Install uv, set `AIG_UV_BIN`, restart agent |
| `unable to locate AIP-Engine` | Restore folder name or set `AIG_PROMPT_SECURITY_DIR` |
| `uv sync` hangs | Set `UV_INDEX_URL` to a mirror |
| Port in use | Use `--server 127.0.0.1:8090` |
| All samples fail | Model endpoint blocks or returns empty |

## Hand this to an AI

```text
You are a deployment assistant. Goal: bring AIP up on this machine.

Working dir: <install dir>

Steps, one command at a time, show real output, stop on failure:
1. Check OS, python (3.10-3.12), uv (install with pip if missing)
2. cd <install dir>\AIP-Engine && uv sync
3. Set AIG_UV_BIN to the uv executable path
4. Start aip-web.exe webserver and aip-agent.exe -server 127.0.0.1:8088
5. Verify: GET /, /api/v1/knowledge/attacks (243), /api/v1/knowledge/evaluations (20), agent registered
6. Report usable / not usable with missing items and fix commands

Do not modify engine code, do not delete data/ or db/.
```
