#!/bin/sh
set -eu
here=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
cd "$here/../../../core"
tmp=$(mktemp -d)
trap 'rm -f "$tmp/map.json" && rmdir "$tmp"' EXIT
python3 - "$here" "$tmp" <<'PY'
import json,sys,pathlib
p=pathlib.Path
v=p.cwd()/'aip/logicruntime/rattle_study_test.go'
assert not v.exists()
(p(sys.argv[2])/'map.json').write_text(json.dumps({'Replace':{str(v):str(p(sys.argv[1])/'threshold_test.go.txt')}}))
PY
go test -overlay "$tmp/map.json" -count=1 -v -run '^TestStudy' ./aip/logicruntime
