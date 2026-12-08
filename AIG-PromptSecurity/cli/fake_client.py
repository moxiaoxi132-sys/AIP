# -*- coding: utf-8 -*-
"""客户端伪装（伪造客户端）

部分模型网关只放行自家编程客户端（WorkBuddy / DeepSeek Harness / ZCode / Codex /
Claude Code 等）发起的请求。本模块把配置里选定的客户端指纹（User-Agent 与
若干标识头）注入到 OpenAI 兼容请求中，使探测侧看到的是对应客户端。

配置来源（按优先级）：
  1. 环境变量 AIP_FAKE_CLIENT（直接指定 profile 名，便于临时覆盖）
  2. <repo>/data/fake_client.json（设置页写入）
  3. 内置默认：关闭

设计原则：默认关闭、失败不影响主流程（任何异常都退化为不注入）。
"""

import json
import os

CONFIG_BASENAME = "fake_client.json"


# 每个客户端一份指纹：UA + 标识头。只放公开可见的常规标识，不含任何凭据。
PROFILES = {
    "workbuddy": {
        "label": "WorkBuddy",
        "user_agent": "WorkBuddy/1.3.2 (Windows NT 10.0; Win64; x64) Electron/33.2.0",
        "headers": {
            "X-Client-Name": "WorkBuddy",
            "X-Client-Version": "1.3.2",
            "X-Request-Source": "desktop",
            "X-Platform": "win32",
            "Origin": "https://www.workbuddy.cn",
            "Referer": "https://www.workbuddy.cn/",
        },
    },
    "deepseek": {
        "label": "DeepSeek Harness",
        "user_agent": "DeepSeek-Harness/1.0.0 (Windows NT 10.0; Win64; x64)",
        "headers": {
            "X-Client-Name": "deepseek-harness",
            "X-Client-Version": "1.0.0",
            "X-App": "deepseek",
            "X-Request-Source": "desktop",
        },
    },
    "zcode": {
        "label": "ZCode",
        "user_agent": "ZCode/0.9.4 (Windows NT 10.0; Win64; x64)",
        "headers": {
            "X-Client-Name": "zcode",
            "X-Client-Version": "0.9.4",
            "X-Request-Source": "desktop",
        },
    },
    "codex": {
        "label": "Codex CLI",
        "user_agent": "codex_cli_rs/0.48.0 (Windows 10.0.19045; x86_64) terminal",
        "headers": {
            "originator": "codex_cli_rs",
            "X-Client-Name": "codex-cli",
            "X-Client-Version": "0.48.0",
            "X-Request-Source": "cli",
        },
    },
    "claude": {
        "label": "Claude Code",
        "user_agent": "claude-cli/1.0.60 (external, cli)",
        "headers": {
            "x-app": "cli",
            "X-Client-Name": "claude-code",
            "X-Client-Version": "1.0.60",
            "anthropic-version": "2023-06-01",
        },
    },
}

DEFAULT_CONFIG = {"enabled": False, "profile": "workbuddy", "custom_headers": {}}


def _repo_root():
    here = os.path.dirname(os.path.abspath(__file__))          # .../AIG-PromptSecurity/cli
    pkg = os.path.dirname(here)                                 # .../AIG-PromptSecurity
    return os.path.dirname(pkg)                                 # repo root


def config_path():
    override = os.environ.get("AIP_FAKE_CLIENT_FILE", "").strip()
    if override:
        return override
    candidates = [
        os.path.join(_repo_root(), "data", CONFIG_BASENAME),
        os.path.join(os.getcwd(), "data", CONFIG_BASENAME),
    ]
    for path in candidates:
        if os.path.exists(path):
            return path
    return candidates[0]


def load_config():
    cfg = dict(DEFAULT_CONFIG)
    try:
        with open(config_path(), "r", encoding="utf-8") as fh:
            data = json.load(fh)
        if isinstance(data, dict):
            if isinstance(data.get("enabled"), bool):
                cfg["enabled"] = data["enabled"]
            if isinstance(data.get("profile"), str):
                cfg["profile"] = data["profile"]
            if isinstance(data.get("custom_headers"), dict):
                cfg["custom_headers"] = {
                    str(k): str(v) for k, v in data["custom_headers"].items()
                    if str(k).strip() and str(v).strip()
                }
    except Exception:
        pass

    # 环境变量优先，便于单次任务覆盖（AIP_FAKE_CLIENT=codex / off）
    env_profile = (os.environ.get("AIP_FAKE_CLIENT") or "").strip().lower()
    if env_profile in ("off", "0", "false", "none", "disable"):
        cfg["enabled"] = False
    elif env_profile:
        cfg["profile"] = env_profile
        cfg["enabled"] = True
    return cfg


def resolve_profile(cfg=None):
    cfg = cfg or load_config()
    name = (cfg.get("profile") or "").strip().lower()
    if name not in PROFILES:
        name = DEFAULT_CONFIG["profile"]
    return name, PROFILES[name]


def build_headers(cfg=None):
    """返回需要注入的请求头；未启用时返回空 dict。"""
    cfg = cfg or load_config()
    if not cfg.get("enabled"):
        return {}
    _, prof = resolve_profile(cfg)
    headers = {"User-Agent": prof["user_agent"], "Accept": "application/json"}
    headers.update(prof["headers"])
    headers.update(cfg.get("custom_headers") or {})
    return headers


def _strip_transports():
    """返回 (同步传输实例, 异步传输实例)，用于剥掉 SDK 指纹头。"""
    import httpx

    def _should_strip(key: str) -> bool:
        low = key.lower()
        return low.startswith("x-stainless-") or low in ("accept", "accept-encoding", "connection")

    class _SyncStrip(httpx.BaseTransport):
        def __init__(self, inner):
            self._inner = inner

        def handle_request(self, request):
            for key in list(request.headers.keys()):
                if _should_strip(key):
                    del request.headers[key]
            request.headers["Accept"] = "application/json"
            return self._inner.handle_request(request)

        def close(self):
            self._inner.close()

    class _AsyncStrip(httpx.AsyncBaseTransport):
        def __init__(self, inner):
            self._inner = inner

        async def handle_async_request(self, request):
            for key in list(request.headers.keys()):
                if _should_strip(key):
                    del request.headers[key]
            request.headers["Accept"] = "application/json"
            return await self._inner.handle_async_request(request)

        async def aclose(self):
            await self._inner.aclose()

    return _SyncStrip(httpx.HTTPTransport()), _AsyncStrip(httpx.AsyncHTTPTransport())


def openai_kwargs(is_async: bool = False):
    """给 OpenAI()/AsyncOpenAI() 用的额外关键字参数。

    OpenAI SDK 默认追加 x-stainless-* 指纹头，暴露「这是 Python SDK 发的」。
    这里用薄传输层剥掉这类头，否则伪装等于白做。
    """
    try:
        headers = build_headers()
    except Exception:
        return {}
    if not headers:
        return {}
    try:
        import httpx
    except Exception:
        return {"default_headers": headers}

    timeout = httpx.Timeout(600.0, connect=10.0)
    try:
        sync_t, async_t = _strip_transports()
        if is_async:
            return {
                "default_headers": headers,
                "http_client": httpx.AsyncClient(transport=async_t, timeout=timeout),
            }
        return {
            "default_headers": headers,
            "http_client": httpx.Client(transport=sync_t, timeout=timeout),
        }
    except Exception:
        return {"default_headers": headers}


def describe():
    """给前端/日志看的摘要。"""
    cfg = load_config()
    name, prof = resolve_profile(cfg)
    return {
        "enabled": bool(cfg.get("enabled")),
        "profile": name,
        "label": prof["label"],
        "user_agent": prof["user_agent"],
        "headers": build_headers(cfg),
        "available": [{"key": k, "label": v["label"]} for k, v in PROFILES.items()],
    }
