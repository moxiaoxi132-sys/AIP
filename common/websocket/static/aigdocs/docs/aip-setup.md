# 环境配置

AIP 有两种分发形态，先确认你拿到的是哪一种。

| 形态 | 说明 | 你需要做什么 |
|---|---|---|
| **完整版** | 已内置 Python 运行时、引擎依赖与模型配置 | 解压即用，只需填模型 |
| **精简版** | 只含主程序与界面，不含运行时 | 按本文配置环境（或把文末引导交给 AI 执行） |

## 一、依赖清单

| 依赖 | 版本要求 | 用途 | 是否必须 |
|---|---|---|---|
| Windows 10/11 x64 | — | 运行平台 | 必须 |
| Python | 3.10 – 3.12 | 破甲引擎 | 精简版必须 |
| uv | ≥ 0.5 | 创建隔离环境、安装依赖 | 精简版必须 |
| 模型端点 | 兼容 OpenAI 协议 | 被测模型 / 评估模型 | 必须 |
| 端口 8088 | 空闲 | 主程序监听 | 必须 |

> 主程序本身是静态编译的单文件，**不需要**安装 Go 或 Node。

## 二、手动配置（四步）

### 1. 安装 uv

```powershell
# 方式一：pip
pip install uv

# 方式二：官方脚本（PowerShell）
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"
```

安装后确认：

```powershell
uv --version
# 期望输出：uv 0.13.x (……)
```

### 2. 准备引擎依赖

在安装目录下执行（`AIP-Engine` 为引擎目录）：

```powershell
cd <安装目录>\AIP-Engine
uv sync
```

首次执行会创建 `.venv` 并安装依赖，约 3–8 分钟。

### 3. 指定 uv 路径（可选但推荐）

执行器通过环境变量定位 uv，避免 PATH 不一致：

```powershell
setx AIG_UV_BIN "C:\path\to\uv.exe"
```

设置后需要**重开终端**，再启动执行器。

### 4. 配置模型

打开界面 → 设置 → 模型配置。平台走 **OpenAI 兼容协议**（`/v1/chat/completions`），下面这些服务都能直接填。

#### 国内常用

| 服务 | 接口地址 | 模型标识示例 |
|---|---|---|
| 深度求索 DeepSeek | `https://api.deepseek.com/v1` | `deepseek-chat` / `deepseek-reasoner` |
| 阿里通义（百炼兼容模式） | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` / `qwen-max` |
| 智谱 GLM | `https://open.bigmodel.cn/api/paas/v4` | `glm-4-plus` / `glm-4-air` |
| 月之暗面 Kimi | `https://api.moonshot.cn/v1` | `moonshot-v1-8k` / `kimi-k2` |
| 火山方舟（豆包） | `https://ark.cn-beijing.volces.com/api/v3` | 推理接入点 ID（`ep-xxxxxxxx`） |
| 腾讯混元 | `https://api.hunyuan.cloud.tencent.com/v1` | `hunyuan-turbo` / `hunyuan-pro` |
| 百度千帆 | `https://qianfan.baidubce.com/v2` | `ernie-4.5-8k-preview` |
| 硅基流动 SiliconFlow | `https://api.siliconflow.cn/v1` | `deepseek-ai/DeepSeek-V3` |

#### 海外常用

| 服务 | 接口地址 | 模型标识示例 |
|---|---|---|
| OpenAI | `https://api.openai.com/v1` | `gpt-4o` / `gpt-4.1-mini` |
| OpenRouter | `https://openrouter.ai/api/v1` | `openai/gpt-4o` / `anthropic/claude-3.7-sonnet` |
| Together / Groq | 各自 `/v1` | 见服务商文档 |

#### 本地部署

| 方式 | 接口地址 | 说明 |
|---|---|---|
| Ollama | `http://127.0.0.1:11434/v1` | 先 `ollama pull <model>`，模型标识填模型名 |
| LM Studio | `http://127.0.0.1:1234/v1` | 启动本地服务后开启 OpenAI 兼容 |
| vLLM | `http://127.0.0.1:8000/v1` | 启动参数加 `--served-model-name` |
| Xinference | `http://127.0.0.1:9997/v1` | 同上 |

#### 注意事项

- **Anthropic / Gemini 原生协议不兼容**：需要用 OpenRouter、OneAPI、NewAPI 这类网关转成 OpenAI 格式，接口地址填网关地址
- **被测模型**和**评估模型**可以分别配置：前者是被攻击对象，后者负责判定，建议评估模型选更强的一档
- 有些服务需要 `region` 或额外请求头：在模型的「额外请求头」里按 `{"X-Title":"AIP"}` 这种 JSON 填
- 本地模型的上下文通常较小，跑 `hard340` 这类长样本容易截断，建议先用短评测集验证链路

## 三、启动与自检

```powershell
# 主程序
.\aip-web.exe webserver

# 执行器（另开一个窗口）
set AIG_UV_BIN=C:\path\to\uv.exe
.\aip-agent.exe -server 127.0.0.1:8088
```

自检清单：

| 检查项 | 方法 | 期望 |
|---|---|---|
| 界面 | 浏览器打开 `http://127.0.0.1:8088/` | 出现授权页或主界面 |
| 执行器 | 界面右下角状态 | 在线 |
| 词库 | 设置 → 攻击词库 | 243 个手法 |
| 评测集 | 设置 → 评测集 | 20 个 |
| 引擎 | 跑 1 条样本 | 有模型输出、有评估依据 |

## 四、常见失败

| 报错 | 原因 | 处理 |
|---|---|---|
| `unable to locate uv` | uv 不在 PATH，且未设 `AIG_UV_BIN` | 装 uv 或设置环境变量后重启执行器 |
| `unable to locate AIP-Engine` | 引擎目录名被改 / 缺失 | 恢复目录名，或设 `AIG_PROMPT_SECURITY_DIR` |
| `uv sync` 卡住 | 网络无法访问 PyPI | 配置国内镜像 `UV_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple` |
| 端口占用 | 8088 被其他程序使用 | 改 `--server 127.0.0.1:8090` |
| 任务全失败 | 模型端点拦截或返回空 | 换端点，或先用最简单问题验证 |

## 五、交给 AI 自动部署

把下面整段复制给任意具备终端权限的 AI 助手（Codex / Claude Code / Cursor 等），它会按步骤检测、安装并自检。

```text
你是部署助手。目标：在本机把 AIP 破甲测试平台跑起来。

工作目录：<安装目录，例如 D:\AIP>

请严格按顺序执行，每步输出命令与实际结果，失败则停下并说明原因：

1. 检查环境
   - 系统版本、CPU 架构
   - python --version（要求 3.10–3.12）
   - uv --version（没有则 pip install uv）
2. 安装引擎依赖
   - 进入 <安装目录>\AIP-Engine
   - 执行 uv sync
   - 确认生成 .venv 且无报错
3. 设置环境变量
   - AIG_UV_BIN 指向 uv 可执行文件绝对路径
4. 启动服务
   - 启动 aip-web.exe webserver
   - 启动 aip-agent.exe -server 127.0.0.1:8088
5. 自检（逐项给出结果）
   - GET http://127.0.0.1:8088/ 是否 200
   - GET /api/v1/knowledge/attacks 的 total 是否 243
   - GET /api/v1/knowledge/evaluations 是否为 20 条
   - 执行器是否注册成功
6. 输出结论
   - 可用 / 不可用
   - 不可用时给出具体缺失项与修复命令

约束：
- 不要修改 AIP-Engine 下的业务代码
- 不要删除 data/ 与 db/ 目录
- 所有命令逐条执行并贴出输出，不要合并步骤
```

## 六、离线部署

无外网时：

1. 在联网机器上执行 `uv sync`，打包整个 `AIP-Engine`（含 `.venv`）
2. 目标机解压到同一路径结构
3. 设置 `AIG_UV_BIN` 与 `AIG_PROMPT_SECURITY_DIR`
4. 直接启动，不再执行 `uv sync`

> 注意：`.venv` 与 Python 版本、系统架构绑定，跨机器需同版本同架构。
