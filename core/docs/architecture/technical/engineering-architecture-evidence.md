---
title: Cognitive 工程架构评审的基线与反例复现
status: Draft
version: v0.2
designed_at: 2026-12-20
last_updated: 2026-12-20
approved_at: null
parent: engineering-architecture.md
---

# 工程架构评审的基线与反例复现

供[工程架构评审稿](engineering-architecture.md)复核。除另有说明外从仓库的 `core/` 目录执行，使用本机已有 Go、Python 3 与 Ruby。核对环境为 macOS arm64、Go 1.26.4。初次检查 `dev` 的 `8d302a8780ec`，定稿复核 `497365f74ecd`，两次均含 2026-12-20 本机未提交内容。这两次提交间仅有 `insight/` 周报变化，产品源码范围摘要相同。单独检出任一提交都不足以复现。不要把本地配置、生产数据库、凭据或未脱敏资料放入复现包。

## 1. 构建与依赖

```sh
git rev-parse --short=12 HEAD
go version
go env GOOS GOARCH
git -C .. check-ignore -v apps/forge/manifest.yaml
make check
```

本次 `git check-ignore` 命中根 `.gitignore` 第 55 行。首次 `make check` 受本机端口监听限制，四组 HTTP 测试中断。允许监听后整套命令返回 0。下段按构建图计主命令依赖的本仓包、Go 文件与物理行，不含外部依赖、测试和标准生成标记文件。

```python
from collections import Counter
from pathlib import Path
import os, re, subprocess
fmt = "{{.ImportPath}}|{{.Dir}}|{{join .GoFiles \" \"}} {{join .CgoFiles \" \"}}|{{join .Imports \" \"}}"
rows = subprocess.check_output(["go","list","-deps","-f",fmt,"./cmd/cognitive"],
                               env=dict(os.environ,CGO_ENABLED="1")).decode()
packages, files, lines = Counter(), Counter(), Counter()
for row in rows.splitlines():
    name, folder, names, imports = row.split("|")
    if not name.startswith(("dintal.io/harvest/", "github.com/andrew-sillycat/cognitive/core/ontology/")):
        continue
    root = Path(folder)
    layer = root.relative_to(Path.cwd()).parts[0]
    packages[layer] += 1
    for filename in names.split():
        raw = (root/filename).read_bytes()
        if not re.search(rb"^// Code generated .* DO NOT EDIT\.$",raw,re.M):
            files[layer] += 1
            lines[layer] += len(raw.splitlines())
    for dep in imports.split():
        if layer != "fde" and dep.startswith("dintal.io/harvest/fde/"):
            print(name, "->", dep)
for k in sorted(packages):
    print(k,packages[k],files[k],lines[k])
print("all",sum(packages.values()),sum(files.values()),sum(lines.values()))
```

| 目录 | 编译涉及的包 | 文件 | 物理行 |
|---|---|---|---|
| ontology | 20 | 131 | 29,749 |
| foundry | 33 | 216 | 49,621 |
| aip | 18 | 87 | 16,124 |
| platform | 8 | 69 | 10,992 |
| fde | 3 | 25 | 7,885 |
| cmd 和 internal | 2 | 17 | 2,467 |
| 合计 | 84 | 545 | 116,838 |

以下五条是当前从 FDE 以外直接指向 FDE 的边，构建范围限主命令。目标纯内核为零，组合启动仍可按需注册产品。

```text
platform/transport → fde/factory
platform/transport → fde/workspace
cmd/cognitive      → fde/factory
cmd/cognitive      → fde/sopdiscovery
cmd/cognitive      → fde/workspace
```

## 2. 产品源码计数

以下规则涵盖选定的 Go、Web 和文档解析器源码，含未跟踪但未被忽略的文件。保留空行和注释，跳过测试及 `testdata`、符号链接、标准 Go 生成文件与图标字体。它是评审用的明确范围，尚未逐文件鉴定死代码。若产品迁出这些目录，须把后继路径加入清单后再计数，并分别追踪新增功能、外移与替代实现。否则相同代码换位置也会被误记为减少。

```python
from pathlib import Path
from collections import Counter
import hashlib, re, subprocess

def git(*args):
    return subprocess.check_output(["git", *args]).decode()

paths = git("ls-files", "-z", "--cached", "--others", "--exclude-standard")
totals, files = Counter(), Counter()
values = hashlib.sha256()
for name in sorted(set(paths.split("\0")) - {""}):
    p = Path(name)
    if not p.is_file() or p.is_symlink():
        continue
    if "testdata" in p.parts or re.search(r'(_test\.go$|\.(spec|test)\.|(^|/)test_[^/]*\.py$)', name):
        continue
    if p.parts[0] in "ontology platform foundry aip fde cmd internal".split() and p.suffix == ".go":
        key = "go"
    elif (name.startswith("web/src/") or re.match(r"packages/[^/]+/src/",name)) and p.suffix in {".ts",".tsx",".js",".vue",".css",".scss"} and p.name != "iconfont.js":
        key = "web"
    elif name.startswith("doc-providers/") and p.suffix == ".py":
        key = "parser"
    else:
        continue
    raw = p.read_bytes()
    if re.search(rb"^// Code generated .* DO NOT EDIT\.$", raw, re.M):
        continue
    totals[key] += len(raw.splitlines())
    files[key] += 1
    values.update(name.encode() + b"\0" + hashlib.sha256(raw).digest())
print(files, totals, sum(totals.values()), values.hexdigest())
```

本轮结果为 587 个 Go 文件、400 个 Web 文件和 3 个解析器文件。全部文件共 270,021 行。按相对路径和内容计算的范围摘要为 `61fb0c33e5a42bf3d189609913562a59514e4b60f312d1af289e118f733c3845`。这项摘要不覆盖模型、工具、测试、构建配置与依赖，不能当成软件发布号。

## 3. 缺陷与回归

```sh
git -C .. log --no-merges --format='%s' | grep -Eic '^fix'
git -C .. log --no-merges --format='%s' -- core | grep -Eic '^fix'
go test -count=1 -v ./cmd/cognitive ./foundry/sceneview ./foundry/snapshot \
  ./foundry/osdk ./aip/osdk ./platform/transport \
  -run '^(TestGraphReasoningCredit|TestBatch01TwoCases|TestBatch01TwoFacilities|TestSceneViewsPublishedProjection|TestSceneViewConcurrentSave|TestSceneViewsHTTP|TestT025_SwitchRejectsUnloadable|TestFailClosedConditions|TestObjectSetApplicationScope|TestGatePolarityAndRequiredFacts|TestScopeNameCollisions|TestOSDKRouting|TestOSDKCredit|TestFactoryRuntimeEndpointsRetiredAsserts404)$'
```

下段只查原生入口与标准库导入。它不能判断已存在的循环式测试是否具备属性测试特征，也没有扫描 Web 或第三方框架。

```python
from pathlib import Path
import re
roots = "ontology platform foundry aip fde cmd internal testing".split()
paths = [p for d in roots for p in Path(d).rglob("*_test.go") if p.is_file()]
s = "\n".join(p.read_text() for p in paths)
print("files", len(paths))
for pattern in [r"^func\s+Benchmark\w*\s*\(", r"^func\s+Fuzz\w*\s*\(", r'"testing/quick"']:
    print(pattern, len(re.findall(pattern, s, re.M)))
```

| 核对项 | 本轮结果 | 适用限制 |
|---|---|---|
| 历史候选 | 全仓 21 条，限定 Core 路径 12 条 | 只看当前分支可达的非合并提交标题。迁移前路径会遗漏，提交正文可能包含其他修复 |
| Go 测试 | 289 个文件。Benchmark、Fuzz、testing/quick 分别为 0、0、0 | 文件扫描不等于已执行用例数 |
| 关系探索试点 | 1 个顶层用例内比较页面查询、自动识别与手选的 4 项技能 | 使用进程内 HTTP 请求。检查结构化输出和运行元数据，未启动外部模型 |
| 案卷、场景、快照 | 6 个顶层用例。双案 2 组、发布投影、并发保存、HTTP 权限及修订号、拒绝不可装载模型 | 本机隔离样例，当时未验证当前数据库服务或产品浏览器用例 |
| 应用与退役路径 | OSDK 6 个顶层用例与退役路由 1 个顶层用例 | 授权、对象集、条件、命名、路由和授信流程。尚未完成独立消费者的脱离源码构建 |

## 4. K01 反例怎样复现

脚本启动[现有授信样例生成器](../../../scripts/testdata/credit/main.go)，在独立的 Supabase 容器中打开它产生的授信账本，使用生产 HTTP 处理程序、登记函数与图服务。只对该新库插入合成企业和边。调用者是租户 `synthetic-credit`、机构 `demo` 的只读用户 `bob`，身份由进程内注入。没有替换图算法、固定返回值或调用模型。

在 `core/` 先执行 `make native`，再运行下段命令可直接从本文提取后面的 Go 程序。程序退出时清理自己生成的临时目录。需要 Go 能写入本机缓存。

```sh
python3 - <<'PY'
import pathlib, subprocess, tempfile
src = pathlib.Path("docs/architecture/technical/engineering-architecture-evidence.md").read_text()
code = src.split("`" * 3 + "go\n", 1)[1].split("\n" + "`" * 3, 1)[0]
with tempfile.TemporaryDirectory(prefix="cognitive-review-") as d:
    path = pathlib.Path(d) / "k01.go"
    path.write_text(code + "\n")
    subprocess.run(["go","run",str(path)], check=True)
PY
```

**当前复验。** 在隔离 Supabase 和原生 CypherLite 上运行下列程序。总边数依次为 18、5,018、9,999、10,000、10,004、10,005 和 10,018 时，三节点画布均返回 3 条路径，`truncated=false`。将一万条画布外关系重新编号后结果仍为 3 条。该实验只覆盖限定画布的查询。

下列为切换前保留的历史反例数据，不能用于当前性能承诺。`a` 表示画布外新增关系的编号在原关系之前，`z` 为相同的外部边重新编号后排在原关系之后。耗时会随负载变化。应优先核对 `edges`、`paths` 和 `truncated`。

```text
base edges=18 paths=3 truncated=false p50=662.542µs p95=1.30775ms
a edges=5018 paths=3 truncated=false p50=9.9495ms p95=10.8595ms
a edges=9999 paths=3 truncated=false p50=19.355958ms p95=20.604917ms
a edges=10000 paths=3 truncated=true p50=19.605333ms p95=19.921125ms
a edges=10004 paths=3 truncated=true p50=19.678125ms p95=27.366083ms
a edges=10005 paths=2 truncated=true p50=19.640084ms p95=24.056875ms
a edges=10018 paths=0 truncated=true p50=19.439625ms p95=19.754625ms
z edges=10018 paths=3 truncated=true p50=19.358791ms p95=26.728ms
```

独立复核只看画布内部。林甲到青川制造有任职、实控、出资三条边，青川制造到一号厂房有一条押品物权边。三节点的简单路径都经过青川制造，故有三条。样例关系中任职、实控、出资和物权边的编号分别为 `relations.csv:3`、`relations.csv:5`、`relations.csv:19`、`relations.csv:10`。按字符串排序时实控边是原始 18 条关系的第 14 条。新增 9,987 条靠前的边时，它移至第 10,001 位，刚好落在读取上限之外。新增 10,000 条靠前的边时，原始边全部移出读取窗口。

每组排除 3 次预热，记录 30 次处理时长，采用最近秩的第 15 与第 29 个观测。程序还核对每组请求的响应码、函数名称以及去掉运行编号后的组内稳定性。它只打印跨组差异，不能把今天的 0 条写成将来必须保留的业务答案。修复应另用独立枚举器检验三个边序列及截断语义。

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "cognitive-k01-")
	must(err)
	defer os.RemoveAll(dir)
	dsn, stop, err := testsupabase.Start(ctx)
	must(err)
	defer func(){must(stop())}()
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit")
	cmd.Env = append(os.Environ(), "COGNITIVE_FIXTURE_DB_URL="+dsn, "TMPDIR="+dir)
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	must(err)
	root := strings.TrimSpace(string(raw))
	if filepath.Dir(root) != dir || !strings.HasPrefix(filepath.Base(root), "credit-demo-") {
		panic("拒绝使用临时目录之外的数据")
	}
	model, err := loader.LoadYAML(filepath.Join(root, "ontology.yaml"))
	must(err)
	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	const tenant = "synthetic-credit"
	snap := snapshot.NewLive(model)
	sets, err := objectset.New(ctx, db, snap)
	must(err)
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	logic, err := logicassets.NewStore(ctx, db)
	must(err)
	h := transport.NewHandler(transport.Deps{
		PilotTenant: tenant, GraphReasoning: graphreasoning.New(db, snap, sets),
		ObjectSets: sets, Functions: fn, LogicAssets: logic, LogicRuntime: &logicruntime.Runtime{Store: logic},
	})
	user := authn.Principal{TenantID: tenant, OrgID: "demo", Subject: "bob", Permissions: []string{"factory:read"}}
	const body = `{"mode":"paths","sourceId":"PER-A","targetId":"ASSET-A","direction":"both","maxHops":3,"scopeNodeIds":["PER-A","ORG-A","ASSET-A"]}`
	measure := func(label string) {
		var n int
		must(db.QueryRow("SELECT count(*) FROM entity_relation WHERE tenant_id=$1", tenant).Scan(&n))
		var times []time.Duration
		var r graphreasoning.QueryResponse
		var first string
		for i := -3; i < 30; i++ {
			req := httptest.NewRequest("POST", "/api/cognitive/graph-reasoning/query", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			req = req.WithContext(authn.WithPrincipal(ctx, user))
			start := time.Now()
			h.ServeHTTP(w, req)
			elapsed := time.Since(start)
			if w.Code != 200 {
				panic(w.Body.String())
			}
			r = graphreasoning.QueryResponse{}
			must(json.Unmarshal(w.Body.Bytes(), &r))
			if r.FunctionRun == nil || r.FunctionRun.ID != "graphFindPaths" {
				panic("unexpected query route")
			}
			r.FunctionRun.RunID = ""
			canonical, err := json.Marshal(r)
			must(err)
			if first != "" && first != string(canonical) {
				panic("non-repeatable result")
			}
			first = string(canonical)
			if i >= 0 {
				times = append(times, elapsed)
			}
		}
		slices.Sort(times)
		fmt.Printf("%s edges=%d paths=%d truncated=%t p50=%s p95=%s\n", label, n, len(r.Paths), r.Truncated, times[14], times[28])
	}
	measure("base")
	tx, err := db.Begin()
	must(err)
	for i := 0; i < 200; i++ {
		id := fmt.Sprintf("EX-%03d", i)
		_, err = tx.Exec(`INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props,lifecycle_state)
            VALUES($1::text, 'Organization', $2, jsonb_build_object('credit_code',$1::text),jsonb_build_object('credit_code',$1::text,'name',$1::text), 'active')`, id, tenant)
		must(err)
	}
	must(tx.Commit())
	added := 0
	for _, end := range []int{5000, 9981, 9982, 9986, 9987, 10000} {
		tx, err = db.Begin()
		must(err)
		for i := added; i < end; i++ {
			_, err = tx.Exec(`INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,properties,review_state,lifecycle_state)
                VALUES($1,$2,$3,'supply_trade',$4,'{}','approved','active')`, fmt.Sprintf("a%05d", i), tenant, fmt.Sprintf("EX-%03d", i/100), fmt.Sprintf("EX-%03d", 100+i%100))
			must(err)
		}
		must(tx.Commit())
		added = end
		measure("a")
	}
	_, err = db.Exec(`UPDATE entity_relation SET relation_id='z'||substr(relation_id,2) WHERE tenant_id=$1 AND relation_id ~ '^a[0-9]+$'`, tenant)
	must(err)
	measure("z")
}
```

## 5. 便携检查和方案实际加载

先从仓库根目录执行以下命令，两条命令分别记录结果。

```sh
make solutions-check
make test-industry
```

2026-12-20 的工作区中，第一项通过，78 份 YAML 和 2 份方案清单通过便携检查，12 项脚本测试通过。第二项首次还遇到本机监听限制，放开回环监听后重跑，仍有 6 个包、8 个顶层测试失败。按包计为 loader 1 项、factingestion 1 项、pipeline 2 项、catalog 1 项、logic 2 项、factory 1 项。均在加载福田经济运行分析时失败。[首个用例](../../../ontology/loader/solution_loader_industry_test.go#L14)指向 `futian-economic-analysis`。

下面从 `core/` 执行。对现有两个一级子目录分别调用[产品加载器](../../../ontology/loader/solution_loader.go#L276)。第一次用原代码记录返回值。[加载器](../../../ontology/loader/yaml_loader.go#L44)默认只返回错误总数和第一条消息。第二次以 Go 的临时源码覆盖参数 `-overlay` 增加逐条打印，按错误码统计。覆盖只对这个临时进程生效，不改仓库、不跳过校验，并断言两次原始返回一致。该段程序用于诊断，即便程序打印完毕也要查看各方案的实际返回。未来的发布作业必须让候选加载失败返回非零退出码。

```python
from pathlib import Path
import subprocess, tempfile, json
from collections import Counter
with tempfile.TemporaryDirectory(prefix="cognitive-verify-") as d:
    folder = Path(d)
    src = Path("ontology/loader/yaml_loader.go").resolve()
    original = src.read_text()
    anchor = "report := modelcheck.ValidateModel(m)"
    assert original.count(anchor)==1
    log = '''
    for _, item := range report.Issues {
        if item.Severity == modelcheck.SeverityError {
            fmt.Printf("issue %s %s %s\\n", item.Code, item.Location, item.Message)
        }
    }
'''
    overlay = folder/"with_codes.go"
    overlay.write_text(original.replace(anchor,anchor+log))
    mapping = folder/"source.json"
    mapping.write_text(json.dumps({"Replace":{str(src):str(overlay)}}))
    test = folder/"review.go"
    test.write_text('''package main
import ("fmt"; "os"; "github.com/andrew-sillycat/cognitive/core/ontology/loader")
func main() {
    for _, dir := range os.Args[1:] {
        v, err := loader.LoadSolution(dir)
        if err != nil { fmt.Println(dir, err); continue }
        fmt.Println(dir, v.SolutionID, v.Version, len(v.Model.EntityTypes))
    }
}
''')
    dirs = sorted(str(p.parent) for p in Path("../solutions/solutions").glob("*/solution.yaml"))
    for path in dirs:
        for extra in [[],["-overlay",str(mapping)]]:
            out = subprocess.check_output(["go","run",*extra,str(test),path],text=True)
            errors = [v for v in out.splitlines() if v.startswith("issue ")]
            public = "\n".join(v for v in out.splitlines() if not v.startswith("issue "))
            if not extra:
                baseline = public
                print(public.splitlines()[:2])
            else:
                assert public==baseline
                print(Counter(e.split()[1] for e in errors))
```

| 方案 | 原始结果 | 诊断 |
|---|---|---|
| 福田经济运行分析 0.6.1，preview | 模型检查拒绝，首条为 `analysis-claim.evidence_refs` 的 `list:ref:evidence` 类型不受支持 | `property.type_invalid` 72、`entity.identity_external` 22、`entity.identity_cardinality` 1，合计 95。是同一份模型的 95 条诊断，不能按 8 个失败用例重复累加 |
| 华胜经营分析 0.1.0，draft | 解析 `operating-logic.yaml` 时，字符串 `actual` 等不能读入 `solutionLogicPort`，字符串 `percentage` 不能读入输出映射 | 在模型校验前失败，错误码统计为空不代表加载成功。它不属于前述福田用例 |

根目录另有[尽调设计草案](../../../../solutions/domains/credit-due-diligence/README.md)，没有对应的可发现应用清单。不能把本轮产品内置授信样例的查询结果当作该草案的安装结果。

## 6. 首客的同号、状态与局部修改

在 `core/` 中执行。沿用[原生客户实验](enterprise-agent-os.md)的最小模型和网关。只在临时副本补一次「改名但没有提供状态」的调用。走真实 Supabase 迁移、对象网关和存储适配器，退出时删除该程序创建的临时库。不使用生产资料。已有网关用字符串接收状态，本次用空字符串表达未提供状态时的 Go 零值。

```python
from pathlib import Path
import subprocess, tempfile
source = Path("docs/architecture/technical/enterprise-agent-os.md").read_text()
code = source.split(chr(96)*3+"go\n",1)[1].split("\n"+chr(96)*3,1)[0]
needle = 'fmt.Println("requested", req.BusinessState, "stored", stored.BusinessState, "seq", stored.Seq)'
assert code.count(needle) == 1
extra = '''
            req.BusinessState = ""
            req.Props["name"] = "只改名称"
            _, e = g.UpdateObject(ctx, req)
            must(e)
            after, err := store.Get(ctx, id)
            must(err)
            fmt.Printf("rename name=%s before=%q after=%q seq=%d\\n",
                after.Props["name"], stored.BusinessState, after.BusinessState, after.Seq)
'''
with tempfile.TemporaryDirectory(prefix="cognitive-crm-") as d:
    file = Path(d)/"review.go"
    file.write_text(code.replace(needle,needle+extra))
    subprocess.run(["go","run",str(file)],check=True)
```

本次输出如下，未来修复时按正文第 5 节的业务预期验收。

```text
created true rows 1 stored 首家客户 seq 1
reopened 首家客户 1
created true rows 1 stored 同号再次登记 seq 1
requested active stored new seq 1
rename name=只改名称 before="new" after="" seq=2
```

这里没有验证生产权限、原生 CRM 页面、并发冲突或外部同步。第二次同号创建在现有存储中沿用冲突更新语义。将来应分别测试来源同步和原生新建，并在隔离环境核对前后状态、修订号、回执与未变化的对象。

## 7. 一条担保的审核状态如何改变互保结果

对[授信测试](../../../cmd/cognitive/graph_reasoning_test.go#L205)的临时副本增加一项检查。测试程序建立独立的合成授信 Supabase 环境，沿用已有的 Go 服务和 HTTP 处理器。先完成原测试的只读校验，再将星桥供应链对青川集团的担保从已批准改为待审核，最后恢复。每次只改一行的审核状态，每次查询都单独检查无写入。生产数据和源码均不变。

在 `core/` 用 Python 3 运行以下代码。

```python
from pathlib import Path
import json, subprocess, tempfile
src = Path('cmd/cognitive/graph_reasoning_test.go').resolve()
anchor = 't.Run("page skills",'
original = src.read_text()
assert original.count(anchor) == 1
extra = r'''t.Run("one guarantee review state", func(t *testing.T) {
		q := `{"mode":"cycles","preset":"guarantee_cycles","anchorId":"ORG-B"}`
		checkRing := func(want int) {
			t.Helper()
			prior := changes()
			got := run(q)
			if changes() != prior { t.Fatal("query wrote to database") }
			if got.Truncated || len(got.Cycles) != want || len(got.Graph.Edges) != 3*want {
				t.Fatalf("expected %d complete rings, got %+v", want, got)
			}
			t.Logf("cycles=%d truncated=%v edges=%d", len(got.Cycles), got.Truncated, len(got.Graph.Edges))
		}
		checkRing(1)
		for _, state := range []string{"pending","approved"} {
			res, err := store.ExecContext(ctx, `UPDATE entity_relation SET review_state=?
				WHERE tenant_id=$1 AND from_entity_id='ORG-C' AND to_entity_id='ORG-B'
				AND relation_type='external_guarantee' AND lifecycle_state='active'`, state, tenant)
			if err != nil { t.Fatal(err) }
			n, err := res.RowsAffected()
			if err != nil || n != 1 { t.Fatalf("rows=%d, err=%v", n, err) }
			t.Logf("ORG-C -> ORG-B review_state=%s", state)
			if state=="pending" { checkRing(0) } else { checkRing(1) }
		}
	})
	'''
with tempfile.TemporaryDirectory(prefix="cognitive-ring-") as tmp:
    replacement = Path(tmp) / src.name
    replacement.write_text(original.replace(anchor, extra + anchor))
    overlay = Path(tmp) / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(src): str(replacement)}}))
    subprocess.run(["go", "test", "-mod=readonly", "-overlay="+str(overlay), "-count=1",
                    "-v", "./cmd/cognitive", "-run", "^TestGraphReasoningCredit$"], check=True)
```

| 测试库中该关系的审核状态 | 返回的互保环数 | 环上边数 | 截断 |
|---|---:|---:|---|
| 初始已批准 | 1 | 3 | 否 |
| 待审核 | 0 | 0 | 否 |
| 恢复批准 | 1 | 3 | 否 |

`TestGraphReasoningCredit` 及其页面技能子测试均通过。这里只验证审核状态对当前关系查询的影响。修改测试库的方式只用于隔离变量，不能作为产品写入路径。没有调用 SAG2、外部图库或生产模型，不能推断文档检索的命中率。
