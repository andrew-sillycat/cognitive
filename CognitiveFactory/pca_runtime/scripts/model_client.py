#!/usr/bin/env python3
"""runtime 模型客户端：只用标准库 urllib，不依赖 openai SDK。

不用 SDK 的原因：本机 .venv 里 openai 的 pydantic_core 原生库被 macOS 代码签名
策略拦住，系统 Python 又有 PEP 668 保护。OpenAI 兼容接口本身就是一个 JSON POST，
标准库足够，零依赖也让 CI 更简单。

安全：API key 只从 eval/.env 读，任何日志与异常信息里都不回显 key。
"""

from __future__ import annotations

import contextlib
import hashlib
import http.client
import json
import os
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parents[4]
EVAL_DIR = REPO_ROOT / "eval"
if str(EVAL_DIR) not in sys.path:
    sys.path.insert(0, str(EVAL_DIR))

from secret_store import resolve_secret  # noqa: E402

DEFAULT_ENV_PATH = Path("eval/.env")
# Keep the normal request budget unchanged, while allowing long, multi-item
# evaluation cases to opt into a larger gateway timeout without code changes.
DEFAULT_TIMEOUT = float(os.getenv("EVENTROUTING_MODEL_TIMEOUT", "120"))
MAX_ATTEMPTS_PER_MODEL = 2
RETRY_BACKOFF_SECONDS = 2.0
# 这些状态码重试有意义；4xx 里除 429 之外重试只是浪费。
RETRYABLE_STATUS = {408, 429, 500, 502, 503, 504}
MODEL_CALL_SNAPSHOT_SCHEMA = "pca-model-call-snapshot/1.0"
MODEL_CALL_SNAPSHOT_MODES = {"off", "reuse_or_create", "refresh"}

# 关闭推理模式，避免推理 token 挤占结构化业务结果的可用输出空间。
#
# 实测（kimi-k2.6，同一 prompt）：
#   无参数                      reasoning 65 token
#   reasoning.exclude=true      reasoning 647 token（只是不回传思维链，推理照做，更糟）
#   reasoning.enabled=false     reasoning 0
#   thinking.type=disabled      reasoning 0（历史兼容写法）
#
# 两个键一起发：不同模型认不同键，不认的会忽略。
NO_REASONING_PARAMS = {
    "thinking": {"type": "disabled"},
    "reasoning": {"enabled": False},
}


class ModelError(RuntimeError):
    """模型调用失败。消息里绝不含 API key。"""


class TruncatedResponseError(ModelError):
    """输出撞上 max_tokens 硬上限被截断（finish_reason == "length"）。

    单独成类是因为处置方式与其他失败相反：原样重试必然再次截断，只是白等一轮。
    调用方应压缩上下文或按 WorkItem 拆分后再试。
    """

    def __init__(
        self,
        message: str,
        *,
        partial_text: str = "",
        completion_tokens: int = 0,
        max_tokens: int = 0,
    ) -> None:
        super().__init__(message)
        self.partial_text = partial_text
        self.completion_tokens = completion_tokens
        self.max_tokens = max_tokens


def load_env(path: Path | None = None) -> dict[str, str]:
    """读 .env。不覆盖已存在的进程环境变量。"""
    env_path = Path(path or DEFAULT_ENV_PATH)
    values: dict[str, str] = {}
    if env_path.exists():
        for raw_line in env_path.read_text(encoding="utf-8").splitlines():
            line = raw_line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            key, value = line.split("=", 1)
            values[key.strip()] = value.strip().strip('"').strip("'")
    for key, value in values.items():
        os.environ.setdefault(key, value)
    return values


# provider -> .env 变量前缀。默认 sensenova，它指向一个聚合网关（53 个模型）。
# ark 是火山方舟；用它需要先在方舟控制台开通模型，否则返回 ModelNotOpen。
PROVIDER_PREFIX = {
    "sensenova": "SENSENOVA",
    "sense": "SENSENOVA",
    "default": "SENSENOVA",
    "ark": "ARK",
    "doubao": "ARK",
}


def resolve_settings(
    env_path: Path | None = None,
    *,
    provider: str | None = None,
    model: str | None = None,
) -> dict[str, Any]:
    """解析端点配置。base_url 必须是 OpenAI 兼容根地址（通常以 /v1 结尾）。

    provider 优先级：显式参数 > LLM_PROVIDER 环境变量 > sensenova。
    model 显式参数会顶掉 .env 里的主模型，便于 A/B 换模型而不改配置文件。
    """
    load_env(env_path)
    selected = str(
        provider or os.getenv("LLM_PROVIDER") or "sensenova"
    ).strip().lower()
    prefix = PROVIDER_PREFIX.get(selected)
    if not prefix:
        supported = sorted(set(PROVIDER_PREFIX))
        raise ModelError(f"不支持的 provider: {selected}，可选 {supported}")

    base_url = (os.getenv(f"{prefix}_BASE_URL") or "").rstrip("/")
    api_key = resolve_secret(
        os.getenv(f"{prefix}_API_KEY") or os.getenv("OPENAI_API_KEY") or ""
    )
    primary = str(model or os.getenv(f"{prefix}_MODEL") or "").strip()
    fallbacks = [
        name.strip()
        for name in (os.getenv(f"{prefix}_FALLBACK_MODELS") or "").split(",")
        if name.strip()
    ]
    if not base_url:
        raise ModelError(f"缺少 {prefix}_BASE_URL")
    if not api_key:
        raise ModelError(f"缺少 {prefix}_API_KEY")
    if not primary:
        raise ModelError(f"缺少 {prefix}_MODEL")

    models: list[str] = []
    for name in (primary, *fallbacks):
        if name and name not in models:
            models.append(name)
    return {
        "provider": selected,
        "base_url": base_url,
        "api_key": api_key,
        "models": models,
        "primary_model": primary,
    }


def list_models(
    env_path: Path | None = None,
    *,
    provider: str | None = None,
) -> list[str]:
    """查端点可用模型。换模型前先看清有什么，别靠猜。"""
    settings = resolve_settings(env_path, provider=provider)
    request = urllib.request.Request(
        f"{settings['base_url']}/models",
        headers={"Authorization": f"Bearer {settings['api_key']}"},
    )
    with urllib.request.urlopen(request, timeout=45) as response:
        payload = json.loads(response.read().decode("utf-8", errors="replace"))
    return sorted(
        str(row.get("id") or "") for row in payload.get("data") or []
    )


def _looks_like_html(text: str) -> bool:
    head = text.lstrip()[:200].lower()
    return head.startswith("<!doctype") or head.startswith("<html")


def _finish_reason(payload: dict[str, Any]) -> str:
    choices = payload.get("choices") or []
    if not choices:
        return ""
    return str(choices[0].get("finish_reason") or "")


def _extract_text(payload: dict[str, Any]) -> str:
    """取模型正文。

    推理模型把思维链放在 reasoning / reasoning_content，且**推理 token 计入
    max_tokens**。复杂任务下推理可能吃光预算导致 content 为空——此时思维链里
    往往已经包含了目标 JSON，从中兜底提取比直接失败更有用。
    """
    choices = payload.get("choices") or []
    if not choices:
        raise ModelError("响应缺少 choices")
    message = choices[0].get("message") or {}
    content = message.get("content")
    if isinstance(content, list):
        # 有些网关返回分段内容数组
        content = "".join(
            part.get("text", "") for part in content if isinstance(part, dict)
        )
    if isinstance(content, str) and content.strip():
        return content

    for key in ("reasoning_content", "reasoning"):
        fallback = message.get(key)
        if isinstance(fallback, str) and "{" in fallback:
            extracted = _largest_json_object(fallback)
            if extracted:
                return extracted

    reasoning_tokens = (
        (payload.get("usage") or {})
        .get("completion_tokens_details", {})
        .get("reasoning_tokens")
    )
    hint = (
        f"，推理占用 {reasoning_tokens} token（推理计入 max_tokens）"
        if reasoning_tokens
        else ""
    )
    raise ModelError(f"响应 content 为空{hint}")


def _largest_json_object(text: str) -> str | None:
    """从自由文本里抠出最长的完整 JSON 对象。用于从思维链兜底提取结果。"""
    best: str | None = None
    for start in range(len(text)):
        if text[start] != "{":
            continue
        depth = 0
        for end in range(start, len(text)):
            if text[end] == "{":
                depth += 1
            elif text[end] == "}":
                depth -= 1
                if depth == 0:
                    candidate = text[start : end + 1]
                    try:
                        json.loads(candidate)
                    except json.JSONDecodeError:
                        break
                    if best is None or len(candidate) > len(best):
                        best = candidate
                    break
    return best


def strip_json_fence(text: str) -> str:
    """模型常把 JSON 包在 ```json 围栏里。"""
    stripped = text.strip()
    if stripped.startswith("```"):
        lines = stripped.splitlines()
        if lines and lines[0].startswith("```"):
            lines = lines[1:]
        if lines and lines[-1].strip().startswith("```"):
            lines = lines[:-1]
        stripped = "\n".join(lines).strip()
    return stripped


class OpenAICompatClient:
    """OpenAI 兼容 /chat/completions 客户端。纯标准库。"""

    def __init__(
        self,
        settings: dict[str, Any] | None = None,
        *,
        timeout: float = DEFAULT_TIMEOUT,
        env_path: Path | None = None,
        provider: str | None = None,
        model: str | None = None,
    ) -> None:
        self.settings = settings or resolve_settings(
            env_path, provider=provider, model=model
        )
        self.timeout = timeout
        snapshot_root = str(os.getenv("PCA_MODEL_CALL_SNAPSHOT_DIR") or "").strip()
        self.model_call_snapshot_dir = Path(snapshot_root) if snapshot_root else None
        self.model_call_snapshot_mode = str(
            os.getenv("PCA_MODEL_CALL_SNAPSHOT_MODE") or "off"
        ).strip()
        if self.model_call_snapshot_mode not in MODEL_CALL_SNAPSHOT_MODES:
            raise ModelError(
                "PCA_MODEL_CALL_SNAPSHOT_MODE 必须是 off、reuse_or_create 或 refresh"
            )
        if self.model_call_snapshot_mode != "off" and self.model_call_snapshot_dir is None:
            raise ModelError("启用模型调用快照时必须配置 PCA_MODEL_CALL_SNAPSHOT_DIR")
        self._last_snapshot_hit = False
        self.usage: dict[str, int] = {
            "calls": 0,
            "snapshot_hits": 0,
            "prompt_tokens": 0,
            "completion_tokens": 0,
            "truncated": 0,
        }

    def _endpoint(self) -> str:
        root = self.settings["base_url"]
        return f"{root}/chat/completions"

    @staticmethod
    def _digest(value: Any) -> str:
        encoded = json.dumps(
            value,
            ensure_ascii=False,
            sort_keys=True,
            separators=(",", ":"),
        ).encode("utf-8")
        return hashlib.sha256(encoded).hexdigest()

    def _snapshot_identity(self, body: dict[str, Any]) -> dict[str, str]:
        # Only digests are persisted: evaluation prompts can contain source
        # documents and must not be copied into a replay index.
        return {
            "schema_version": MODEL_CALL_SNAPSHOT_SCHEMA,
            "endpoint_sha256": hashlib.sha256(
                self._endpoint().encode("utf-8")
            ).hexdigest(),
            "request_sha256": self._digest(body),
        }

    def _snapshot_path(self, identity: dict[str, str]) -> Path:
        if self.model_call_snapshot_dir is None:
            raise ModelError("模型调用快照目录未配置")
        key = self._digest(identity)
        return self.model_call_snapshot_dir / key[:2] / f"{key}.json"

    def _load_snapshot(self, identity: dict[str, str]) -> dict[str, Any] | None:
        if self.model_call_snapshot_mode != "reuse_or_create":
            return None
        path = self._snapshot_path(identity)
        if not path.is_file():
            return None
        value = json.loads(path.read_text(encoding="utf-8"))
        if value.get("identity") != identity:
            raise ModelError(f"模型调用快照身份不匹配: {path}")
        payload = value.get("payload")
        if not isinstance(payload, dict) or self._digest(payload) != value.get(
            "payload_sha256"
        ):
            raise ModelError(f"模型调用快照内容校验失败: {path}")
        return payload

    def _save_snapshot(
        self,
        identity: dict[str, str],
        payload: dict[str, Any],
    ) -> None:
        if self.model_call_snapshot_mode == "off":
            return
        path = self._snapshot_path(identity)
        path.parent.mkdir(parents=True, exist_ok=True)
        value = {
            "schema_version": MODEL_CALL_SNAPSHOT_SCHEMA,
            "identity": identity,
            "payload_sha256": self._digest(payload),
            "payload": payload,
            "boundary": "只冻结模型响应；不保存请求正文、不读取评测Gold、不进入运行制品",
        }
        temporary = path.with_suffix(f".{os.getpid()}.tmp")
        temporary.write_text(
            json.dumps(value, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
        try:
            if self.model_call_snapshot_mode == "refresh":
                temporary.replace(path)
            else:
                try:
                    os.link(temporary, path)
                except FileExistsError:
                    pass
        finally:
            temporary.unlink(missing_ok=True)

    def _request(self, body: dict[str, Any]) -> dict[str, Any]:
        request = urllib.request.Request(
            self._endpoint(),
            data=json.dumps(body, ensure_ascii=False).encode("utf-8"),
            method="POST",
            headers={
                "Content-Type": "application/json",
                "Accept": "application/json",
                "Authorization": f"Bearer {self.settings['api_key']}",
            },
        )
        with urllib.request.urlopen(request, timeout=self.timeout) as response:
            raw = response.read().decode("utf-8", errors="replace")
        if _looks_like_html(raw):
            raise ModelError("收到网关 HTML 而非 API JSON，请确认 base_url 含 /v1")
        try:
            return json.loads(raw)
        except json.JSONDecodeError as exc:
            raise ModelError(f"响应不是合法 JSON: {raw[:200]}") from exc

    def _post(self, body: dict[str, Any]) -> dict[str, Any]:
        self._last_snapshot_hit = False
        identity = self._snapshot_identity(body)
        cached = self._load_snapshot(identity)
        if cached is not None:
            self._last_snapshot_hit = True
            return cached
        payload = self._request(body)
        self._save_snapshot(identity, payload)
        return payload

    def call(
        self,
        *,
        system: str,
        user: str,
        stage: str = "",
        max_tokens: int | None = None,
        temperature: float = 0.0,
        json_object: bool = True,
        verbose: bool = False,
    ) -> str:
        """调模型并返回文本。按 models 顺序做 fallback，每个模型内部重试一次。

        verbose=True 时把每次尝试打到 stderr——静默重试在多分钟耗时下无法
        判断是在正常等待还是已经卡死，这是可观测性问题，不是可选的美化。
        """
        errors: list[str] = []
        for model in self.settings["models"]:
            body: dict[str, Any] = {
                "model": model,
                "messages": [
                    {"role": "system", "content": system},
                    {"role": "user", "content": user},
                ],
                "temperature": temperature,
                "stream": False,
                **NO_REASONING_PARAMS,
            }
            if max_tokens is not None:
                body["max_tokens"] = max_tokens
            if json_object:
                body["response_format"] = {"type": "json_object"}

            for attempt in range(1, MAX_ATTEMPTS_PER_MODEL + 1):
                started = time.monotonic()
                if verbose:
                    print(
                        f"    [{stage}] {model} 尝试 {attempt}/"
                        f"{MAX_ATTEMPTS_PER_MODEL} "
                        f"(prompt {len(system) + len(user)} 字符, "
                        f"max_tokens {'unbounded' if max_tokens is None else max_tokens})",
                        file=sys.stderr,
                        flush=True,
                    )
                try:
                    payload = self._post(body)
                    usage = payload.get("usage") or {}
                    # 先判截断再取正文。撞上硬上限时原样重试必然再次截断，
                    # 只是白等一轮，应由调用方压缩上下文或拆分后重试。
                    if self._last_snapshot_hit:
                        self.usage["snapshot_hits"] += 1
                    else:
                        self.usage["calls"] += 1
                    if _finish_reason(payload) == "length":
                        self.usage["truncated"] += 1
                        if not self._last_snapshot_hit:
                            self.usage["prompt_tokens"] += int(
                                usage.get("prompt_tokens") or 0
                            )
                            self.usage["completion_tokens"] += int(
                                usage.get("completion_tokens") or 0
                            )
                        partial = ""
                        with contextlib.suppress(ModelError):
                            partial = _extract_text(payload)
                        raise TruncatedResponseError(
                            f"[{stage}] {model} 输出达到模型长度上限被截断（completion "
                            f"{usage.get('completion_tokens')} tokens）",
                            partial_text=partial,
                            completion_tokens=int(
                                usage.get("completion_tokens") or 0
                            ),
                            max_tokens=int(max_tokens or 0),
                        )
                    text = _extract_text(payload)
                    if verbose:
                        print(
                            f"    [{stage}] {model} OK "
                            f"{time.monotonic() - started:.1f}s, "
                            f"completion {usage.get('completion_tokens')} tokens",
                            file=sys.stderr,
                            flush=True,
                        )
                    if not self._last_snapshot_hit:
                        self.usage["prompt_tokens"] += int(
                            usage.get("prompt_tokens") or 0
                        )
                        self.usage["completion_tokens"] += int(
                            usage.get("completion_tokens") or 0
                        )
                    return text
                except urllib.error.HTTPError as exc:
                    detail = ""
                    if exc.fp:
                        detail = exc.read().decode("utf-8", errors="replace")[:200]
                    # response_format 不被支持时退掉它再试，而不是直接放弃。
                    if exc.code == 400 and json_object and "response_format" in body:
                        body.pop("response_format", None)
                        errors.append(
                            f"{model}[{stage}]: 400 不支持 response_format，已退化重试"
                        )
                        continue
                    errors.append(f"{model}[{stage}]: HTTP {exc.code} {detail}")
                    if exc.code not in RETRYABLE_STATUS:
                        break
                except TruncatedResponseError:
                    # 不重试、不 fallback——换模型同样会截断，直接交给调用方缩小请求。
                    if verbose:
                        print(
                            f"    [{stage}] {model} 截断 "
                            f"{time.monotonic() - started:.1f}s，"
                            f"交由调用方压缩后重试",
                            file=sys.stderr,
                            flush=True,
                        )
                    raise
                except (
                    urllib.error.URLError,
                    http.client.RemoteDisconnected,
                    TimeoutError,
                    ModelError,
                ) as exc:
                    errors.append(f"{model}[{stage}]: {type(exc).__name__} {exc}")
                if verbose and errors:
                    print(
                        f"    [{stage}] {model} 失败 "
                        f"{time.monotonic() - started:.1f}s: {errors[-1][:120]}",
                        file=sys.stderr,
                        flush=True,
                    )
                if attempt < MAX_ATTEMPTS_PER_MODEL:
                    time.sleep(RETRY_BACKOFF_SECONDS * attempt)
        raise ModelError(
            "全部模型调用失败:\n  " + "\n  ".join(errors[-6:])
        )

    def call_json(
        self,
        *,
        system: str,
        user: str,
        stage: str = "",
        max_tokens: int | None = None,
        verbose: bool = False,
    ) -> dict[str, Any]:
        """调模型并解析成 dict；格式坏时只重生成一次，不修补半成品。"""
        last_error: ModelError | None = None
        for format_attempt in range(2):
            retry_instruction = (
                "\n\n上一次输出不是合法 JSON。本次只输出一个严格合法的 JSON 对象，"
                "检查数组括号、逗号和双引号，不要附加说明。"
                if format_attempt else ""
            )
            text = self.call(
                system=system + retry_instruction,
                user=user,
                stage=(f"{stage}_json_retry" if format_attempt else stage),
                max_tokens=max_tokens,
                verbose=verbose,
            )
            cleaned = strip_json_fence(text)
            try:
                parsed = json.loads(cleaned)
            except json.JSONDecodeError as exc:
                # 部分兼容网关即使声明 response_format，仍会在 JSON 前后附加说明。
                # 只接受其中本身可独立通过 json.loads 的完整对象；绝不修补或猜测
                # 截断内容，避免把模型半成品伪装成有效业务结果。
                complete_object = _largest_json_object(cleaned)
                if complete_object is not None:
                    parsed = json.loads(complete_object)
                else:
                    truncated = not cleaned.rstrip().endswith(("}", "]"))
                    hint = (
                        "输出被截断（JSON 未闭合）"
                        if truncated
                        else "输出格式错误"
                    )
                    last_error = ModelError(
                        f"[{stage}] {hint}（{exc.msg}，行 {exc.lineno} 列 {exc.colno}）: "
                        f"head={cleaned[:180]} tail={cleaned[-120:]}"
                    )
                    if format_attempt == 0:
                        continue
                    raise last_error from exc
            if not isinstance(parsed, dict):
                last_error = ModelError(f"[{stage}] 模型输出不是 JSON 对象")
                if format_attempt == 0:
                    continue
                raise last_error
            return parsed
        raise last_error or ModelError(f"[{stage}] 模型输出不是合法 JSON 对象")


def ping(
    env_path: Path | None = None,
    *,
    provider: str | None = None,
    model: str | None = None,
) -> str:
    client = OpenAICompatClient(
        env_path=env_path, provider=provider, model=model
    )
    return client.call(
        system="你是连通性探测器。",
        user="只回复：OK",
        stage="ping",
        max_tokens=16,
        json_object=False,
    )


def _main() -> int:
    import argparse

    parser = argparse.ArgumentParser(description="runtime 模型客户端自检")
    parser.add_argument("--provider", help="sensenova（默认）或 ark")
    parser.add_argument("--model", help="临时指定模型，不改 .env")
    parser.add_argument(
        "--list-models", action="store_true", help="列出端点可用模型"
    )
    args = parser.parse_args()

    if args.list_models:
        for name in list_models(provider=args.provider):
            print(f"  {name}")
        return 0

    settings = resolve_settings(provider=args.provider, model=args.model)
    print(f"provider: {settings['provider']}")
    print(f"base_url: {settings['base_url']}")
    print(f"models:   {settings['models']}")
    print(f"api_key:  已加载 {len(settings['api_key'])} 字符（不回显）")
    try:
        print(f"ping:     {ping(provider=args.provider, model=args.model).strip()}")
    except ModelError as exc:
        print(f"ping 失败: {exc}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(_main())
