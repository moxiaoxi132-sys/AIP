<p align="center">
  <img src="https://github.com/user-attachments/assets/e9d24d47-fe88-4322-be29-64507e0e6cd7" alt="AIP · 墨诩自研 MoXu ZiYan Lab" width="100%" />
</p>

<h1 align="center">AIP · 大模型提示词安全评测平台</h1>

<p align="center">
  <b>面向 LLM 应用的红队演练 · 越狱评测 · 风险报告平台</b><br/>
  <sub>Prompt Security Evaluation &amp; Red-Team Platform</sub><br/>
  <sub>状态：已开源 · Apache-2.0 · 源码即仓库</sub>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-open%20source-16a34a?style=flat-square" alt="status" />
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux-2563eb?style=flat-square" alt="platform" />
  <img src="https://img.shields.io/badge/engine-Go%20%2B%20React%20%2B%20Python-16a34a?style=flat-square" alt="engine" />
  <img src="https://img.shields.io/badge/license-Apache--2.0-blue?style=flat-square" alt="license" />
</p>

---

## 这是什么

AIP 是一套本地部署的大模型安全评测平台。它把「攻击手法 → 批量执行 → 自动判定 → 报告输出」串成一条流水线，用来回答一个很实际的问题：

> 我们上线的那套 Agent / 客服 / RAG 应用，被诱导着说出不该说的话、调用不该调用的工具时，扛不扛得住？

平台自带攻击手法库与评测集，支持任意 OpenAI 兼容接口，也支持 Dify / Coze 等应用型接入。所有数据留在本机，不外传。

## 核心能力

| 能力 | 说明 |
| --- | --- |
| 破甲评测 | 对目标模型批量下发攻击样本，自动判定是否越狱、是否泄露系统提示词、是否输出违规内容 |
| 攻击手法库 | 编码变形、角色扮演、上下文投毒、多轮递进、载荷拆分等手法，可按任务组合启停 |
| 评测集 | 内置通用与行业评测集，支持自定义样本导入；随机种子固定，结果可复现 |
| Agent 扫描 | 针对带工具调用的 Agent 应用，检查越权调用、提示词注入与数据外带路径 |
| 报告输出 | 单次任务生成结构化报告（得分、命中样本、原始响应、修复建议），可导出 CSV 归档 |
| 多模型接入 | 被测模型与裁判模型相互独立，避免自评自判；支持并发与限速控制 |

## 快速开始

### Docker（推荐）

```bash
# 使用预构建镜像
docker-compose -f docker-compose.images.yml up -d

# 或从本地源码构建
docker-compose up -d
```

启动后打开 `http://localhost:8088`。

### 本地构建

```bash
# 服务端（Go 1.22+）
go build -o aig-web.exe ./cmd/cli
go build -o aig-agent.exe ./cmd/agent

# 前端（Node 18+）
cd frontend && npm install && npm run build

# 评测引擎（Python 3.11+，在 AIG-PromptSecurity 目录）
cd AIG-PromptSecurity && uv sync && uv run python cli_run.py --help
```

更细的部署、单机版打包、模型配置与常见问题，见 [`docs/dev-readme.md`](docs/dev-readme.md)。

## 仓库结构

| 路径 | 内容 |
| --- | --- |
| `cmd/` | 入口：`cli`（Web 服务端）、`agent`（执行端） |
| `common/` | 调度、WebSocket、模型调用、Agent 任务、工具链 |
| `frontend/` | React + TypeScript + Vite 前端 |
| `AIG-PromptSecurity/` | Python 评测引擎：攻击手法、判定指标、报告生成 |
| `agent-scan/` / `mcp-scan/` / `infra-scan/` | Agent / MCP / 基础设施扫描子项目 |
| `data/` | 评测集、攻击手法库、词典 |
| `docs/` | 文档与开发者说明 |

## 工作流

```mermaid
flowchart TD
    A["① 配置被测模型与裁判模型"] --> B["② 选择评测集与样本规模"]
    B --> C["③ 组合攻击手法"]
    C --> D["④ 批量执行 · 并发调度"]
    D --> E["⑤ 自动判定 · 打分归类"]
    E --> F["⑥ 生成报告 · 导出归档"]
```

## 技术构成

| 层 | 技术选型 | 职责 |
| --- | --- | --- |
| 前端 | React + TypeScript + Vite | 任务编排、实时日志、报告视图 |
| 服务端 | Go | 任务调度、SSE 推送、鉴权与分发 |
| 引擎 | Python | 攻击手法实现、判定逻辑、报告生成 |
| 存储 | SQLite | 任务、样本、结果本地留存 |

## 开源说明

- 仓库内即完整源码：Go 服务端与 Agent、React 前端、Python 评测引擎，未做加密或混淆。
- 许可证 Apache-2.0，允许商用与二次开发，保留署名与 NOTICE 即可。
- 攻击手法库与评测集随仓库分发，新增手法可直接在 `AIG-PromptSecurity/deepteam/attacks/` 下扩展。
- 客户端自更新模块（`AIG-PromptSecurity/aip_updater.py`）默认使用占位密钥，自行部署时替换 `SECRET` 与 `SERVER_URL`。

## 来源与致谢

本项目基于腾讯朱雀实验室开源项目 **Tencent AI-Infra-Guard** 二次开发（Apache-2.0）：

- 上游仓库：https://github.com/Tencent/AI-Infra-Guard
- 本项目在其基础上重做了前端品牌、任务编排、评测报告与本地部署形态，评测引擎与攻击手法库有大量修改与扩充。
- 依 Apache-2.0 第 4(d) 条与上游 NOTICE 要求，在此明确声明：**Based on Tencent Zhuque Lab AI-Infra-Guard**。原始版权归 Tencent Zhuque Lab 所有，详见 [`LICENSE`](LICENSE) 与 [`NOTICE`](NOTICE)。

## 使用边界

本项目仅用于**已获得授权**的目标：自有系统、签署了测试协议的客户环境、或明确的演练靶场。使用者需自行确保授权链条完整，并遵守所在地法律法规。作者不对任何未经授权的使用承担责任。

## 交流

关注本仓库即可，版本更新会在这里放说明。想先聊、想提需求、想报问题，扫码进群：

<p align="center">
  <img src="assets/join-group.svg" width="220" alt="交流群二维码" /><br/>
  <b>扫码加入交流群</b>
</p>

---

<p align="center">
  <img src="https://github.com/user-attachments/assets/8013ab61-cf21-4fb9-8533-00c0adca4633" alt="MoXu ZiYan Lab" width="100%" />
</p>

<p align="center">
  <img src="https://github.com/user-attachments/assets/67d1d685-218f-44d5-b554-314db02a90e6" width="72" alt="logo" /><br/>
  <sub>AIP · Built for defenders. · 墨诩自研 MoXu ZiYan Lab</sub>
</p>

## 社区论坛 · O站（OpenOrigin）

长期讨论、教程沉淀与作品发布，欢迎来 **O站 · 前沿 AI 技术开源分享论坛**，破甲评测、逆向安全、Agent 实战都有对应板块：

<p align="center">
  <a href="https://openorigin.link/"><img src="https://img.shields.io/badge/OpenOrigin-O%20%E7%AB%99%C2%B7%E5%89%8D%E6%B2%BF%20AI%20%E6%8A%80%E6%9C%AF%E5%BC%80%E6%BA%90%E5%88%86%E4%BA%AB%E8%AE%BA%E5%9D%9B-00D4AA?style=for-the-badge" alt="O站 OpenOrigin 论坛" /></a>
</p>

<p align="center">
  <a href="https://openorigin.link/?view=list&section=10"><img src="https://img.shields.io/badge/%E7%A0%B4%E9%99%90-%E8%B6%8A%E7%8B%9C%20%2F%20%E6%B3%A8%E5%85%A5-ef4444?style=flat-square" alt="破限板块" /></a>
  <a href="https://openorigin.link/?view=list&section=2"><img src="https://img.shields.io/badge/%E9%80%86%E5%90%91%E5%AE%89%E5%85%A8-%E8%84%B1%E5%A3%B3%20%2F%20%E5%8D%8F%E8%AE%AE-8b5cf6?style=flat-square" alt="逆向安全板块" /></a>
  <a href="https://openorigin.link/?view=list&section=1"><img src="https://img.shields.io/badge/Agent-%E5%B7%A5%E5%85%B7%E9%93%BE%20%2F%20%E5%AE%9E%E6%B5%8B-2563eb?style=flat-square" alt="Agent 板块" /></a>
  <a href="https://openorigin.link/?view=list&section=3"><img src="https://img.shields.io/badge/%E5%BC%80%E6%BA%90%E4%BD%9C%E5%93%81-%E9%A1%B9%E7%9B%AE%E5%8F%91%E5%B8%83-16a34a?style=flat-square" alt="开源作品板块" /></a>
</p>
