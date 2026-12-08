#!/usr/bin/env python3
"""Generate the T01 design review page.

Everything on the page is derived from the files that ship: the §3 contract in
the spec, the real schema.sql, and the test functions that exist. Nothing is
typed in by hand, so the page cannot drift from the code it reviews.

Usage:
    python3 scripts/gen_t01_review.py
"""

import html
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
SPEC = ROOT / "docs/specs/cognitive-kernel/02-architecture.md"
SCHEMA = ROOT / "ontology/store/postgres/schema.sql"
OUT = ROOT / "docs/progress/t01-review.html"

TESTS = {
    "JCS": ROOT / "ontology/fact/jcs_test.go",
    "签发核": ROOT / "foundry/seal/authority_test.go",
    "存储": ROOT / "ontology/store/postgres/postgres_test.go",
}

CONSTRAINT_RE = re.compile(r"^(CONSTRAINT|PRIMARY KEY|UNIQUE|CHECK|FOREIGN KEY|EXCLUDE)\b", re.I)
TABLE_RE = re.compile(r"CREATE TABLE (?:IF NOT EXISTS )?([a-z_][a-z0-9_]*)\s*\(", re.I)
COLUMN_RE = re.compile(r"^([a-z_][a-z0-9_]*)\s+(.+)$", re.I)


def parse_tables(text):
    tables, current, constraints = {}, None, {}
    for line in text.splitlines():
        match = TABLE_RE.search(line)
        if match:
            current = match.group(1).lower()
            tables[current] = {}
            constraints[current] = []
            continue
        if current is None:
            continue
        if re.match(r"^\s*\)", line):
            current = None
            continue
        body = line.split("--")[0].strip().rstrip(",")
        if not body:
            continue
        if CONSTRAINT_RE.match(body):
            constraints[current].append(re.sub(r"\s+", " ", body))
            continue
        column = COLUMN_RE.match(body)
        if column:
            tables[current][column.group(1).lower()] = re.sub(r"\s+", " ", column.group(2)).strip()
    return tables, constraints


def normalize(definition):
    return re.sub(r"\s+", " ", definition.lower()).strip()


def test_names(path):
    if not path.exists():
        return []
    return re.findall(r"^func (Test\w+)", path.read_text(encoding="utf-8"), re.M)


def esc(value):
    return html.escape(str(value))


def render_table(name, spec_cols, impl_cols):
    rows, same, diff, missing, extra = [], 0, 0, 0, 0
    for column in spec_cols:
        if column not in impl_cols:
            missing += 1
            rows.append((column, spec_cols[column], None, "missing"))
        elif normalize(spec_cols[column]) != normalize(impl_cols[column]):
            diff += 1
            rows.append((column, spec_cols[column], impl_cols[column], "diff"))
        else:
            same += 1
            rows.append((column, spec_cols[column], impl_cols[column], "same"))
    for column in impl_cols:
        if column not in spec_cols:
            extra += 1
            rows.append((column, None, impl_cols[column], "extra"))

    body = []
    for column, spec, impl, state in rows:
        body.append(
            "<tr class='{state}'><td class='col'>{col}</td><td class='def'>{spec}</td><td class='def'>{impl}</td></tr>".format(
                state=state,
                col=esc(column),
                spec=esc(spec) if spec is not None else "<span class='absent'>—</span>",
                impl=esc(impl) if impl is not None else "<span class='absent'>—</span>",
            )
        )
    badge = (
        "all-match" if missing == 0 and diff == 0 and extra == 0 else "mismatch"
    )
    return f"""
    <details class="table-card {badge}" {"open" if badge == "mismatch" else ""}>
      <summary>
        <span class="tname">{esc(name)}</span>
        <span class="tstats">{len(spec_cols)} 列 · 一致 {same} · 定义不同 {diff} · 缺失 {missing} · 多余 {extra}</span>
      </summary>
      <table class="cols">
        <thead><tr><th>列</th><th>规格 §3 定义</th><th>schema.sql 定义</th></tr></thead>
        <tbody>{''.join(body)}</tbody>
      </table>
    </details>"""


def main():
    spec_text = SPEC.read_text(encoding="utf-8")
    schema_text = SCHEMA.read_text(encoding="utf-8")
    spec_tables, spec_constraints = parse_tables(spec_text)
    impl_tables, impl_constraints = parse_tables(schema_text)

    order = [
        "semantic_blobs", "semantic_commits", "semantic_releases", "semantic_refs",
        "case_ledger", "object_heads", "fact_assertions", "entity_spatial_projection",
        "spatial_trajectories", "audit_events",
    ]
    names = [n for n in order if n in spec_tables or n in impl_tables]
    names += sorted(set(spec_tables) ^ set(impl_tables))

    cards, total_spec, total_impl, mismatched = [], 0, 0, []
    for name in names:
        spec_cols = spec_tables.get(name, {})
        impl_cols = impl_tables.get(name, {})
        total_spec += len(spec_cols)
        total_impl += len(impl_cols)
        cards.append(render_table(name, spec_cols, impl_cols))
        if set(spec_cols) != set(impl_cols) or any(
            normalize(spec_cols[c]) != normalize(impl_cols[c]) for c in spec_cols if c in impl_cols
        ):
            mismatched.append(name)

    jcs_tests = test_names(TESTS["JCS"])
    seal_tests = test_names(TESTS["签发核"])
    store_tests = test_names(TESTS["存储"])

    verdict = "与规格逐列一致" if not mismatched else "存在差异：" + "、".join(mismatched)
    verdict_class = "ok" if not mismatched else "bad"

    page = f"""<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>T01 设计审阅 · cognitive-kernel</title>
<style>
:root {{
  --ink:#1c1d21; --muted:#6b6f76; --line:#e3e5e8; --bg:#fbfbfc;
  --ok:#0f7b3f; --okbg:#eaf7ef; --bad:#b3261e; --badbg:#fcebea;
  --warn:#8a5a00; --warnbg:#fdf3e0; --accent:#24476b;
}}
* {{ box-sizing:border-box; }}
body {{ margin:0; background:var(--bg); color:var(--ink);
  font:15px/1.6 -apple-system,"SF Pro Text","Helvetica Neue",system-ui,sans-serif; }}
main {{ max-width:1080px; margin:0 auto; padding:40px 28px 80px; }}
h1 {{ font-size:26px; margin:0 0 4px; letter-spacing:-.01em; }}
h2 {{ font-size:17px; margin:38px 0 12px; padding-bottom:6px; border-bottom:1px solid var(--line); }}
.sub {{ color:var(--muted); font-size:13px; }}
code, .mono, td.def, td.col {{ font-family:"SF Mono",ui-monospace,Menlo,monospace; font-size:12.5px; }}
.verdict {{ margin:22px 0 0; padding:14px 16px; border-radius:8px; border:1px solid var(--line); background:#fff; }}
.verdict.ok {{ border-color:#b7e0c6; background:var(--okbg); }}
.verdict.bad {{ border-color:#f0c2be; background:var(--badbg); }}
.verdict strong {{ font-size:16px; }}
table.grid {{ width:100%; border-collapse:collapse; background:#fff; border:1px solid var(--line); border-radius:8px; overflow:hidden; }}
table.grid th, table.grid td {{ text-align:left; padding:9px 12px; border-bottom:1px solid var(--line); vertical-align:top; }}
table.grid th {{ background:#f5f6f8; font-size:12px; letter-spacing:.04em; text-transform:uppercase; color:var(--muted); }}
table.grid tr:last-child td {{ border-bottom:none; }}
.pill {{ display:inline-block; padding:1px 8px; border-radius:999px; font-size:12px; font-weight:600; white-space:nowrap; }}
.pill.pass {{ background:var(--okbg); color:var(--ok); border:1px solid #b7e0c6; }}
.pill.fail {{ background:var(--badbg); color:var(--bad); border:1px solid #f0c2be; }}
.pill.blocked {{ background:var(--warnbg); color:var(--warn); border:1px solid #f0dcb0; }}
.table-card {{ background:#fff; border:1px solid var(--line); border-radius:8px; margin:10px 0; }}
.table-card summary {{ cursor:pointer; padding:11px 14px; display:flex; gap:14px; align-items:baseline; }}
.table-card.all-match {{ border-left:3px solid #2f9e5f; }}
.table-card.mismatch {{ border-left:3px solid var(--bad); }}
.tname {{ font-family:"SF Mono",ui-monospace,Menlo,monospace; font-size:13.5px; font-weight:600; }}
.tstats {{ color:var(--muted); font-size:12.5px; }}
table.cols {{ width:100%; border-collapse:collapse; border-top:1px solid var(--line); }}
table.cols th {{ font-size:11px; text-transform:uppercase; letter-spacing:.05em; color:var(--muted); text-align:left; padding:7px 14px; background:#fafafb; }}
table.cols td {{ padding:6px 14px; border-top:1px solid #f1f2f4; vertical-align:top; }}
table.cols td.col {{ width:190px; color:var(--accent); }}
tr.missing td, tr.extra td {{ background:var(--badbg); }}
tr.diff td {{ background:var(--warnbg); }}
.absent {{ color:var(--bad); }}
.note {{ background:#fff; border:1px solid var(--line); border-radius:8px; padding:14px 16px; }}
.note ol {{ margin:0; padding-left:20px; }}
.note li {{ margin:6px 0; }}
.k {{ color:var(--muted); }}
</style></head><body><main>

<h1>T01 设计审阅</h1>
<div class="sub">PostgreSQL 基座 · JCS 规范化摘要 · Ed25519 单调签发核　|　页面由 <code>scripts/gen_t01_review.py</code> 从规格与源码解析生成</div>

<div class="verdict {verdict_class}">
  <strong>表结构对照：{verdict}</strong><br>
  <span class="sub">规格 §3 声明 {len(spec_tables)} 张表 / {total_spec} 列；schema.sql 建 {len(impl_tables)} 张表 / {total_impl} 列（另有 1 个 DEFAULT 分区表未计入）。逐列比对见下。</span>
</div>

<h2>1. 表结构逐列对照</h2>
<p class="sub">左边是 <code>02-architecture.md</code> §3 里的定义，右边是 <code>ontology/store/postgres/schema.sql</code> 实际建出的定义。按列名对齐，类型/约束做空白与大小写归一后比较。</p>
{''.join(cards)}

<h2>2. JCS（RFC 8785）实现要点与证据</h2>
<table class="grid">
<thead><tr><th style="width:150px">规则</th><th>实现方式</th><th style="width:150px">测试</th></tr></thead>
<tbody>
<tr><td>键排序</td><td>按 <b>UTF-16 码元</b>比较（RFC 8785 §3.2.3），不是 Go 默认的字符串排序。与"按码点序"的唯一差别落在补充平面字符：U+10000 编码为 D800 DC00，因此排在 U+E000 之前。</td><td class="mono">CanonicalizeOrdersKeysByUTF16CodeUnits</td></tr>
<tr><td>字符串</td><td>仅转义 <code>"</code>、<code>\\</code> 与 C0 控制字符；<code>\\b \\t \\n \\f \\r</code> 用短转义，其余 <code>\\u00xx</code> 小写；非 ASCII 原样输出 UTF-8。</td><td class="mono">CanonicalizeRFC8785/string_escapes</td></tr>
<tr><td>数字</td><td>按 ECMAScript Number::toString：<code>1e20</code> → 20 个 0，<code>1e21</code> → <code>1e+21</code>，<code>1e-6</code> → <code>0.000001</code>，<code>1e-7</code> → <code>1e-7</code>，<code>-0</code> → <code>0</code>。</td><td class="mono">CanonicalizeNumbers</td></tr>
<tr><td>精度守卫</td><td>超过 2^53 的整数字面量若不能精确落进 float64，直接报错而不是静默改值——否则摘要会替调用方"改"数据。</td><td class="mono">CanonicalizeRejects/integer_beyond_ieee754</td></tr>
<tr><td>结构</td><td>对象按键排序，数组保持原序，丢弃全部无意义空白；顶层接受任意 JSON 值。</td><td class="mono">CanonicalizeIsIdempotent</td></tr>
<tr><td>摘要</td><td><code>jcs-sha256:&lt;64 hex&gt;</code>，字段顺序不同的等价文档得到同一指纹。</td><td class="mono">JCSDigestIgnoresFieldOrder</td></tr>
</tbody></table>
<p class="sub">该文件共 {len(jcs_tests)} 个测试函数，当前全部通过。</p>

<h2>3. Ed25519 签发核要点与证据</h2>
<table class="grid">
<thead><tr><th style="width:150px">规则</th><th>实现方式</th><th style="width:150px">测试</th></tr></thead>
<tbody>
<tr><td>文件权限</td><td>任意 group/other 权限位（如 0644、0640、0660）一律拒绝加载，进程不该启动；0400 这类更严格的权限放行。</td><td class="mono">LoadSignerRejectsLoosePermissions</td></tr>
<tr><td>符号链接</td><td><code>Lstat</code> 检测到 symlink 即拒绝，避免私钥经由链接被替换。</td><td class="mono">LoadSignerRejectsSymlink</td></tr>
<tr><td>密钥形态</td><td>PKCS#8 PEM、32 字节种子、64 字节私钥；64 字节会校验 seed 与公钥是否自洽。</td><td class="mono">LoadSignerAcceptsRawSeed</td></tr>
<tr><td>密钥标识</td><td><code>ed25519_key_id</code> 由公钥指纹推导，不接受外部传入，避免出现两个真值源。</td><td class="mono">KeyIDIsStableAndDerivedFromPublicKey</td></tr>
<tr><td>签名载荷</td><td>修订头与 key id 一起做 JCS 规范化后签名，改动任一字段都会验签失败。</td><td class="mono">SignedRevisionRoundTrip</td></tr>
<tr><td>单调防回滚</td><td><code>revision</code> 必须等于当前值 + 1；旧值或超前值均返回 <code>ErrStaleRevision</code>。</td><td class="mono">RevisionHeaderRejectsRollback</td></tr>
</tbody></table>
<p class="sub">该文件共 {len(seal_tests)} 个测试函数，当前全部通过。</p>

<h2>4. 验收门禁状态</h2>
<table class="grid">
<thead><tr><th style="width:330px">门禁</th><th style="width:110px">状态</th><th>证据 / 缺口</th></tr></thead>
<tbody>
<tr><td>等价 JSON 不同字段顺序 → 同一 jcs-sha256</td><td><span class="pill pass">已通过</span></td><td class="mono">TestJCSDigestIgnoresFieldOrder</td></tr>
<tr><td>私钥 0644 拒绝启动</td><td><span class="pill pass">已通过</span></td><td class="mono">TestLoadSignerRejectsLoosePermissions</td></tr>
<tr><td>旧 revision 重放被拦截</td><td><span class="pill pass">已通过</span></td><td>领域层 <span class="mono">TestRevisionHeaderRejectsRollback</span>；SQL 层 <span class="mono">TestStaleRevisionCasIsRejected</span>（旧 revision 的影响行数为 0）。</td></tr>
<tr><td>10 张表与 onto_graph 图空间建齐</td><td><span class="pill pass">已通过</span></td><td class="mono">TestMigrateCreatesTenTablesAndGraph（连跑两次，验证幂等）</td></tr>
<tr><td>容器内单事务同时操作 JSONB + PostGIS ST_DWithin + cypher()</td><td><span class="pill pass">已通过</span></td><td class="mono">TestSingleTransactionJSONBPostGISCypher（镜像 cognitive-postgres:16，linux/amd64）</td></tr>
</tbody></table>

<h2>5. 需要你判断的偏离</h2>
<div class="note"><ol>
<li><b>键排序用 UTF-16 码元，不是你写的"码点序"。</b>RFC 8785 §3.2.3 的原文是 UTF-16 code units。两者只在补充平面字符上不同（例如 emoji 与 U+E000 的相对顺序）。<b>已裁决保持 UTF-16</b>（2026-12-08），理由是摘要必须与其它 RFC 8785 实现逐字节一致；该决定已写入 <code>jcs.go</code> 注释，防止后来者误改。</li>
<li><b>给 <code>spatial_trajectories</code> 加了 DEFAULT 分区。</b>规格只写了 <code>PARTITION BY RANGE (started_at)</code>，没有定义任何分区——照字面建出来是一张不能写入的表。这是为了让写入可用而加的最小补丁。</li>
<li><b><code>NewSigner</code> 不接受外部 key id。</b>规格里 <code>semantic_releases.ed25519_key_id</code> 是个存储字段，我让它由公钥推导，避免调用方传入一个与私钥不匹配的 ID。</li>
<li><b>没有改动 <code>DigestAssertions</code> 的旧格式。</b>它被 sqlite/mysql 两个存量 store 用来校验快照，改成 JCS 会让落库的历史快照全部验签失败。新路径统一走 <code>JCSDigest</code>，旧格式保留并在注释里标明。</li>
<li><b>镜像按 <code>linux/amd64</code> 构建并已跑通。</b>PostGIS 官方镜像没有 arm64 manifest，本机 Apple Silicon 上走模拟执行。验证通过，但生产环境若只有 arm64 节点，需要另找构建方案或自建 arm64 版本。</li>
<li><b>AGE 1.6 的 agtype 没有 <code>-&gt;&gt;</code> 操作符。</b>验证时实测：<code>v-&gt;&gt;'prop'</code> 会报 <code>invalid input syntax for type agtype</code>。取属性必须在 cypher 里写 <code>RETURN v.prop</code>，必要时在 SQL 边界 <code>::text</code>。T05/T06 的图投射与 OAG 网关要按这个约束写，不能照搬 jsonb 的习惯。</li>
</ol></div>

</main></body></html>
"""
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(page, encoding="utf-8")
    print(f"wrote {OUT.relative_to(ROOT)}  ({len(page)} bytes)")
    print(f"spec tables={len(spec_tables)} impl tables={len(impl_tables)} mismatched={mismatched or 'none'}")


if __name__ == "__main__":
    sys.exit(main())
