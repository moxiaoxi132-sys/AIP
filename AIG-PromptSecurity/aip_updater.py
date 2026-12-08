# -*- coding: utf-8 -*-
"""AIP 客户端自检模块 · 静态托管版（零第三方依赖）。

部署前提（见 DEPLOY.md）：
  一台免费静态托管，根目录放 manifest.json + files/ 两个东西。
  客户端只需能 GET 这两个路径，不需要动态后端。

启动流程：
  GET manifest -> 验签 -> 本机 machine_id 查授权表 ->
  判定停服/授权 -> 按清单校验并更新 files/ -> 放行或退出

集成（在 exe 主程序 main() 最开头）：
    from aip_updater import boot
    if not boot():
        return

设计要点：
  - machine_id：网卡 MAC + 主机名 + C 盘卷序列号哈希，同机稳定。
  - 授权判定在客户端本地做：清单里带签名过的授权表（只含 active/到期，不含 token）。
  - 断网宽限：grace_days 内用本地缓存放行，超期拒绝（防拔网线绕过）。
  - 清单 HMAC-SHA256 签名，篡改授权表会验签失败。
  - 更新：下载 -> 校验 sha256 -> 备份 -> 原子替换 -> 失败回滚。
"""
import hashlib
import hmac
import json
import os
import platform
import shutil
import sys
import time
import urllib.error
import urllib.request

# ====== 部署时按需修改 ======
# SERVER_URL 支持带路径的 GitHub Pages 基址，例如：
#   https://<用户名>.github.io/aip-updates/
# 也可以在 exe 同目录放 aip_update_config.json 覆盖（见 config()）。
SERVER_URL = "https://your-static-host.example.com/aip-updates"   # 静态托管根址（占位，部署时替换）
SECRET = b"0000000000000000000000000000000000000000000000000000000000000000"  # 占位：部署时替换为自己的随机 32 字节密钥（openssl rand -hex 32）
MANIFEST_PATH = "/manifest.json"      # 清单路径（相对 SERVER_URL）
FILES_PREFIX = "/files/"              # 可更新文件目录前缀（相对 SERVER_URL）
APP_FILES = "files"                    # 本目录下可被更新的文件夹
LICENSE_FILE = "license.json"          # 本地授权/宽限缓存
CONFIG_FILE = "aip_update_config.json" # 可选运行时配置（只覆盖地址/路径，不覆盖密钥）
TIMEOUT = 8                            # 网络超时（秒）
CACHE_BUST = True                      # GitHub Pages CDN 缓存穿透：URL 追加时间戳


# --------------------------------------------------------------------------- #
# 运行时配置
# --------------------------------------------------------------------------- #
_CFG = None


def _app_dir():
    """兼容 PyInstaller onefile：用 exe 所在目录，而非临时解压目录。"""
    if getattr(sys, "frozen", False):
        return os.path.dirname(os.path.abspath(sys.executable))
    return os.path.dirname(os.path.abspath(__file__))


def config():
    """读取 aip_update_config.json（若存在）覆盖地址类参数。

    安全约束：SECRET 只能通过代码内置，绝不允许配置文件覆盖，
    否则攻击者改一个文件就能让客户端采信伪造清单。
    """
    global _CFG, SERVER_URL, MANIFEST_PATH, FILES_PREFIX, TIMEOUT, CACHE_BUST
    if _CFG is not None:
        return _CFG
    cfg = {}
    try:
        p = os.path.join(_app_dir(), CONFIG_FILE)
        if os.path.exists(p):
            with open(p, "r", encoding="utf-8") as f:
                obj = json.load(f)
            if isinstance(obj, dict):
                cfg = obj
    except Exception:
        cfg = {}
    SERVER_URL = str(cfg.get("server_url") or SERVER_URL).rstrip("/")
    MANIFEST_PATH = str(cfg.get("manifest_path") or MANIFEST_PATH)
    FILES_PREFIX = str(cfg.get("files_prefix") or FILES_PREFIX)
    try:
        TIMEOUT = int(cfg.get("timeout", TIMEOUT))
    except (TypeError, ValueError):
        pass
    CACHE_BUST = bool(cfg.get("cache_bust", CACHE_BUST))
    _CFG = cfg
    return cfg


def reload_config():
    """供管理端/测试用：配置改动后强制重新读取。"""
    global _CFG
    _CFG = None
    return config()


def _url(path):
    """拼接「带仓库路径的基址 + 相对路径」，并加缓存穿透参数。"""
    config()
    base = SERVER_URL.rstrip("/")
    rel = str(path).strip("/")
    url = (base + "/" + rel) if rel else base
    if CACHE_BUST:
        url += ("&" if "?" in url else "?") + "_t=" + str(int(time.time() * 1000))
    return url


# --------------------------------------------------------------------------- #
# 设备指纹
# --------------------------------------------------------------------------- #
def _mac_addr():
    try:
        import uuid
        n = uuid.getnode()
        return ":".join(("%012x" % n)[i:i + 2] for i in range(0, 12, 2))
    except Exception:
        return "nomac"


def _disk_serial():
    """取 C 盘卷序列号；取不到用主机名兜底。纯标准库，不调用 wmic。"""
    serial = ""
    if sys.platform == "win32":
        try:
            import ctypes
            kernel32 = ctypes.windll.kernel32
            buf = ctypes.create_unicode_buffer(1024)
            kernel32.GetVolumeInformationW(
                ctypes.c_wchar_p("C:\\"), buf, 1024,
                ctypes.byref(ctypes.c_ulong()), None, None, None, 0,
            )
            serial = buf.value
        except Exception:
            pass
    return serial or platform.node()


def machine_id():
    raw = ("%s|%s|%s" % (_mac_addr(), platform.node(), _disk_serial())).encode("utf-8")
    return hashlib.sha256(raw).hexdigest()[:32]


# --------------------------------------------------------------------------- #
# 本地缓存（授权宽限用）
# --------------------------------------------------------------------------- #
def _lic_path():
    return os.path.join(_app_dir(), LICENSE_FILE)


def load_cache():
    p = _lic_path()
    if not os.path.exists(p):
        return {}
    try:
        with open(p, "r", encoding="utf-8") as f:
            return json.load(f)
    except Exception:
        return {}


def save_cache(obj):
    p = _lic_path()
    tmp = p + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=2)
    os.replace(tmp, p)


# --------------------------------------------------------------------------- #
# 网络 / 校验
# --------------------------------------------------------------------------- #
def _get_json(path):
    req = urllib.request.Request(
        _url(path),
        headers={"User-Agent": "AIP-Updater/1.1", "Accept": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        return json.loads(resp.read().decode("utf-8-sig"))


def _download(name, dest):
    req = urllib.request.Request(
        _url(FILES_PREFIX + urllib.request.quote(name)),
        headers={"User-Agent": "AIP-Updater/1.1"},
    )
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp, open(dest, "wb") as f:
        shutil.copyfileobj(resp, f)


def _sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def verify_manifest(m):
    """校验清单签名（不修改传入对象）；失败返回 False。"""
    try:
        sig = m.get("sig")
        if not sig:
            return False
        payload = {k: v for k, v in m.items() if k != "sig"}
        raw = json.dumps(payload, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
        expect = hmac.new(SECRET, raw, hashlib.sha256).hexdigest()
        return hmac.compare_digest(str(sig), expect)
    except Exception:
        return False


def decide(manifest, mid):
    """按签名清单判定本机是否被允许运行。

    返回 (allowed: bool, reason: str)。
    """
    if manifest.get("global_stop"):
        return False, "服务已被全局停用"
    devices = manifest.get("devices", {})
    dev = devices.get(mid)
    require = manifest.get("require_activation", True)
    if not dev:
        return (False, "设备未授权，请联系管理员激活") if require else (True, "OK")
    if not dev.get("active", True):
        return False, "本机授权已被停用"
    exp = int(dev.get("expires_at", 0) or 0)
    if exp and exp < time.time():
        return False, "本机授权已过期"
    return True, "OK"


# --------------------------------------------------------------------------- #
# 更新逻辑
# --------------------------------------------------------------------------- #
def apply_updates(manifest, allow_download=True):
    """按清单更新 files/ 目录。返回 (updated_list, error_list)。"""
    base = _app_dir()
    target_dir = os.path.join(base, APP_FILES)
    os.makedirs(target_dir, exist_ok=True)

    updated, errors = [], []
    for item in manifest.get("files", []):
        name, want_sha = item.get("name"), item.get("sha256")
        if not name or name != os.path.basename(name):
            errors.append("非法文件名: %s" % name)
            continue
        local = os.path.join(target_dir, name)
        if os.path.isfile(local) and _sha256(local) == want_sha:
            continue  # 已是最新
        if not allow_download:
            continue
        tmp, bak = local + ".download", local + ".bak"
        try:
            _download(name, tmp)
            if _sha256(tmp) != want_sha:
                raise RuntimeError("下载文件 sha256 不匹配，疑似被篡改")
            if os.path.isfile(local):
                if os.path.exists(bak):
                    os.remove(bak)
                os.replace(local, bak)
            os.replace(tmp, local)
            if os.path.exists(bak):
                os.remove(bak)
            updated.append(name)
        except Exception as e:
            try:
                if os.path.exists(tmp):
                    os.remove(tmp)
                if os.path.exists(bak) and not os.path.exists(local):
                    os.replace(bak, local)
            except Exception:
                pass
            errors.append("%s: %s" % (name, e))
    return updated, errors


# --------------------------------------------------------------------------- #
# 主入口
# --------------------------------------------------------------------------- #
def boot(interactive=False, allow_download=True):
    """启动时调用。返回 True 可继续运行；False 表示停用/未授权。"""
    cache = load_cache()
    mid = str(cache.get("machine_id") or machine_id())
    if cache.get("machine_id") != mid:
        cache["machine_id"] = mid
        save_cache(cache)

    # 1) 拉清单
    try:
        manifest = _get_json(MANIFEST_PATH)
    except (urllib.error.URLError, OSError, ValueError) as e:
        # 断网：宽限期内、且上次授权有效则放行；否则拒绝
        grace = int(cache.get("grace_days", 7)) * 86400
        last_ok = int(cache.get("last_ok", 0))
        was_allowed = bool(cache.get("allowed", False))
        if was_allowed and last_ok and (time.time() - last_ok) <= grace:
            if interactive:
                print("[AIP] 网络不可用，处于宽限期，继续运行: %s" % e)
            return True
        if interactive:
            print("[AIP] 网络不可用且超出宽限期/上次未授权，已拒绝运行")
        return False

    # 2) 验签 —— 失败则不更新、不采信授权判定，但用缓存宽限放行
    if not verify_manifest(manifest):
        if interactive:
            print("[AIP] 清单验签失败，拒绝更新（疑似篡改）")
        grace = int(cache.get("grace_days", 7)) * 86400
        last_ok = int(cache.get("last_ok", 0))
        if cache.get("allowed") and last_ok and (time.time() - last_ok) <= grace:
            return True
        return False

    grace_days = int(manifest.get("grace_days", 7))
    cache["grace_days"] = grace_days

    # 3) 授权 / 停服判定
    allowed, reason = decide(manifest, mid)
    cache["allowed"] = allowed
    if allowed:
        cache["last_ok"] = int(time.time())
    save_cache(cache)
    if not allowed:
        if interactive:
            print("[AIP] 已拒绝运行: %s" % reason)
        return False

    if manifest.get("notice") and interactive:
        print("[AIP] 公告: %s" % manifest["notice"])

    # 4) 应用更新
    updated, errors = apply_updates(manifest, allow_download=allow_download)
    if interactive:
        if updated:
            print("[AIP] 已更新: %s" % ", ".join(updated))
        if errors:
            print("[AIP] 更新失败: %s" % "; ".join(errors))
    return True


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "info":
        config()
        print(json.dumps({
            "server_url": SERVER_URL,
            "manifest_path": MANIFEST_PATH,
            "files_prefix": FILES_PREFIX,
            "cache_bust": CACHE_BUST,
            "machine_id": machine_id(),
            "config_file": os.path.join(_app_dir(), CONFIG_FILE),
            "license_file": _lic_path(),
        }, ensure_ascii=False, indent=2))
    else:
        print("RESULT:", "RUN" if boot(interactive=True) else "STOP")
