"""Live isolated SDK experiment with an approved keyless chat endpoint."""

import argparse
import asyncio
import hashlib
import json
import os
import pathlib
import subprocess
import sys
import tempfile
import time
import uuid

HERE = pathlib.Path(__file__).resolve().parent
CORE = HERE.parents[3] / "core"
TASKS = {
    "paths": "查看样例·林甲到样例·一号厂房的路径。报告总路径数、最短跳数、并列最短条数。",
    "expand": "展开林甲的一跳关联。请报告含起点的对象数、关系数和关联对象。",
    "equity": "林甲在青川制造的直接、间接和合计持股分别是多少？请用股权穿透核实并列出乘法。",
    "cycles": "青川集团参与了哪些互保闭环？请报告环数量、各方名称和担保合计金额。",
    "chain": "先从林甲到一号厂房查路径，再查最短路径上那家企业的股权穿透，解释林甲的持股比例，给出路径数和计算依据。",
    "canvas": "在当前画布范围内，林甲到一号厂房有几条路径？不要查全库。",
    "missing": "帮我从林甲查找路径，但终点还没选好。",
    "narrow": "请只回忆上一轮林甲到一号厂房的结果，一共有几条路径？不要查工具，没记录就答不知道。",
    "fresh": "请只回忆上一轮林甲到一号厂房的结果，一共有几条路径？不要查工具，没记录就答不知道。",
    "follow": "刚才的第三条路径能证明林甲个人拥有这座厂房吗？只根据此前查到的两段关系回答，不要再查。",
}
TASKS["limited"] = TASKS["missing"]
TASKS["single"] = TASKS["cycles"]


def emit(o):
    print(json.dumps(o, ensure_ascii=False), flush=True)


async def start(opts, tmp, scope, durable, grant):
    env = {
        "PATH": os.environ["PATH"],
        "HOME": str(tmp),
        "TRACE": str(tmp / "trace.jsonl"),
        "BRIDGE": str(tmp / "bridge"),
        "LOCAL_ROUTE_TOKEN": uuid.uuid4().hex,
        "MODEL": opts.model,
        "API_BASE": opts.url,
        "PAGE_SCOPE": scope,
        "SYNTHETIC_LEDGER": str(tmp / "fixture"),
        "PREVIEW_DIR": str(tmp / "previews"),
        "SKILL_GRANT": grant,
        "SESSION_DIR": str(tmp / "sessions"),
        "DURABLE": str(int(durable)),
    }
    return await asyncio.create_subprocess_exec(
        "node",
        "--import",
        os.getenv("TSX_ESM", "tsx/esm"),
        str(HERE / "host.mts"),
        cwd=opts.dsh,
        env=env,
        limit=4 * 1024 * 1024,
        stdin=asyncio.subprocess.PIPE,
        stdout=asyncio.subprocess.PIPE,
    )


async def rpc(p, method, params, events):
    seq = uuid.uuid4().hex
    p.stdin.write(
        (
            json.dumps(
                {"jsonrpc": "2.0", "id": seq, "method": method, "params": params}
            )
            + "\n"
        ).encode()
    )
    await p.stdin.drain()
    while True:
        line = await p.stdout.readline()
        if not line:
            raise RuntimeError("DSH exited during " + method)
        msg = json.loads(line)
        if msg.get("id") == seq:
            if "error" in msg:
                raise RuntimeError(msg["error"]["message"][:300])
            return msg.get("result")
        if msg.get("method") == "session.event":
            e = msg["params"]["event"]
            events.append(e)
            if os.getenv("DEBUG_EVENTS"):
                print(
                    e["type"],
                    (
                        str(e["data"])[:440]
                        if e["type"] in ("turn/end", "step/end")
                        else list(e["data"])[:8]
                    ),
                    file=__import__("sys").stderr,
                )


async def batch(opts, tmp, keys, scope="all", resume=False, grant=""):
    p = await start(opts, tmp, scope, opts.durable, grant)
    try:

        async def send(method, params, events):
            return await asyncio.wait_for(rpc(p, method, params, events), 100)

        await send(
            "initialize",
            {
                "provider": "cognitive",
                "model": opts.model,
                "cwd": str(tmp),
                "maxTokens": 1800,
            },
            [],
        )
        for key in keys:
            events = []
            trace = tmp / "trace.jsonl"
            offset = trace.stat().st_size if trace.exists() else 0
            sid = "test-" + ("paths" if key in ("follow", "narrow") else key)
            t = time.monotonic()
            if resume:
                await send("session/resume", {"sessionId": sid}, events)
            await send(
                "session/prompt",
                {
                    "sessionId": sid,
                    "contentBlocks": [{"type": "text", "text": TASKS[key]}],
                },
                events,
            )
            await send("session/wait", {"sessionId": sid}, events)
            texts = [
                "".join(
                    b["text"]
                    for b in e["data"]["message"]["content"]
                    if b["type"] == "text"
                )
                for e in events
                if e["type"] == "assistant/message"
            ]
            calls = (
                [json.loads(x) for x in trace.read_bytes()[offset:].splitlines()]
                if trace.exists()
                else []
            )
            reasons = [
                e["data"]["reason"]["kind"] for e in events if e["type"] == "turn/end"
            ]
            if reasons != ["completed"] or not texts or not texts[-1].strip():
                raise RuntimeError(f"Unsuccessful DSH turn {key}: {reasons}")
            if len(calls) != sum(e["type"] == "tool/call" for e in events) or len(
                calls
            ) != sum(e["type"] == "tool/result" for e in events):
                raise RuntimeError(f"Tool event mismatch {key}")
            for call in calls:
                if call.get("code") != 200 or not call.get("sameAsGraphQuery"):
                    raise RuntimeError("Missing verified preview")
                digest = call["previewHash"]
                raw = (tmp / "previews" / (digest + ".json")).read_bytes()
                if hashlib.sha256(raw).hexdigest() != digest:
                    raise RuntimeError("Invalid preview")
                if opts.export:
                    (opts.export / (digest + ".json")).write_bytes(raw)
            emit(
                {
                    "task": key,
                    "model": opts.model,
                    "scope": scope,
                    "elapsed": round(time.monotonic() - t, 2),
                    "stop": reasons,
                    "events": [e["type"] for e in events],
                    "calls": calls,
                    "answer": texts[-1] if texts else "",
                }
            )
        await send("shutdown", {}, [])
        await asyncio.wait_for(p.wait(), 10)
        if p.returncode:
            raise RuntimeError("nonzero DSH exit")
    finally:
        if p.returncode is None:
            p.kill()
            await p.wait()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--dsh", type=pathlib.Path, required=True)
    parser.add_argument("--url", required=True)
    parser.add_argument("--model", required=True)
    parser.add_argument(
        "--tasks", default="paths,expand,equity,cycles,chain,canvas,missing"
    )
    parser.add_argument("--durable", action="store_true")
    parser.add_argument(
        "--export",
        type=pathlib.Path,
        help="New private output directory for synthetic previews",
    )
    opts = parser.parse_args()
    if os.environ.get("COGNITIVE_PREVIEW_CHILD") != "1":
        subprocess.run(["make", "native"], cwd=CORE, check=True)
        # Keep the caller's relative paths while the Go launcher runs in core.
        with tempfile.TemporaryDirectory(prefix="dsh-runner-") as parent:
            runner = pathlib.Path(parent) / "withsupabase"
            subprocess.run(["go", "build", "-o", str(runner), "./scripts/testdata/withsupabase"], cwd=CORE, check=True)
            raise SystemExit(subprocess.call([str(runner), sys.executable, str(HERE / "run.py"), *sys.argv[1:]]))
    if opts.export:
        opts.export.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="cognitive-dsh-") as work:
        tmp = pathlib.Path(work)
        (tmp / "previews").mkdir()
        # Only the Go bridge needs the temporary service URL. Keep it out of
        # model inputs, subprocess arguments, exported receipts and previews.
        secret = tmp / "database-url"
        secret.touch(mode=0o600, exist_ok=False)
        secret.write_text(os.environ["COGNITIVE_FIXTURE_DB_URL"])
        f = subprocess.check_output(
            ["go", "run", "./scripts/testdata/credit"],
            cwd=CORE,
            env={**os.environ, "TMPDIR": work},
            text=True,
        ).strip()
        pathlib.Path(f).rename(tmp / "fixture")
        subprocess.run(
            ["go", "build", "-o", str(tmp / "bridge"), str(HERE / "bridge.go")],
            cwd=CORE,
            check=True,
        )
        keys = opts.tasks.split(",")
        if "follow" in keys and "narrow" in keys:
            parser.error("run the scope-change experiment separately")
        for mode, code in [("denied", 403), ("stale", 409)]:
            check = subprocess.check_output(
                [str(tmp / "bridge")],
                env={"PAGE_SCOPE": mode, "SYNTHETIC_LEDGER": str(tmp / "fixture")},
                input=json.dumps(
                    {"skill": "graph.find_paths", "objects": ["林甲", "一号厂房"]}
                ),
                text=True,
            )
            if json.loads(check) != {"code": code}:
                raise RuntimeError("failed access test " + mode)
        if any(k in keys for k in ["follow", "narrow"]) and (
            not opts.durable or "paths" not in keys
        ):
            parser.error("resumption needs --durable and paths")
        if set(keys) - set(TASKS):
            parser.error("Unknown tasks")
        asyncio.run(execute(keys, opts, tmp))


async def execute(keys, opts, tmp):
    first = [
        k
        for k in keys
        if k not in ("canvas", "follow", "narrow", "fresh", "limited", "single")
    ]
    if first:
        await batch(opts, tmp, first)
    if "narrow" in keys:
        await batch(opts, tmp, ["narrow"], "canvas", resume=True)
    if "fresh" in keys:
        await batch(opts, tmp, ["fresh"], "canvas")
    if "follow" in keys and opts.durable:
        await batch(opts, tmp, ["follow"], resume=True)
    if "limited" in keys:
        await batch(opts, tmp, ["limited"], grant="graph.find_paths")
    if "single" in keys:
        await batch(opts, tmp, ["single"], grant="graph.cycles")
    if "canvas" in keys:
        await batch(opts, tmp, ["canvas"], "canvas")


if __name__ == "__main__":
    main()
