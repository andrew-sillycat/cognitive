"""Local secret references backed by the macOS login Keychain.

The `.env` file keeps only a `keychain://` reference.  The actual API key is
never returned to the browser and is resolved only inside the local server or
runtime process.
"""
from __future__ import annotations

import shutil
import subprocess
from urllib.parse import urlparse


KEYCHAIN_SCHEME = "keychain"
DEFAULT_SERVICE = "com.eventrouting.eval"


def keychain_reference(account: str, service: str = DEFAULT_SERVICE) -> str:
    return f"{KEYCHAIN_SCHEME}://{service}/{account}"


def _security_command() -> str:
    command = shutil.which("security")
    if not command:
        raise RuntimeError("当前系统没有 macOS security 命令，无法使用 Keychain")
    return command


def store_secret(account: str, value: str, service: str = DEFAULT_SERVICE) -> str:
    secret = str(value or "").strip()
    if not account or not secret:
        raise ValueError("Keychain account 和密钥不能为空")
    subprocess.run(
        [
            _security_command(),
            "add-generic-password",
            "-U",
            "-s",
            service,
            "-a",
            account,
            "-w",
            secret,
        ],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.PIPE,
        text=True,
    )
    return keychain_reference(account, service)


def read_secret(reference: str) -> str:
    parsed = urlparse(str(reference or "").strip())
    if parsed.scheme != KEYCHAIN_SCHEME or not parsed.netloc:
        raise ValueError("不是合法的 Keychain 引用")
    account = parsed.path.lstrip("/")
    if not account:
        raise ValueError("Keychain 引用缺少 account")
    result = subprocess.run(
        [
            _security_command(),
            "find-generic-password",
            "-w",
            "-s",
            parsed.netloc,
            "-a",
            account,
        ],
        check=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    return result.stdout.rstrip("\r\n")


def resolve_secret(value: str | None) -> str:
    raw = str(value or "").strip()
    if not raw.startswith(f"{KEYCHAIN_SCHEME}://"):
        return raw
    try:
        return read_secret(raw)
    except subprocess.CalledProcessError as exc:
        raise RuntimeError("Keychain 中未找到评测台 API Key") from exc

