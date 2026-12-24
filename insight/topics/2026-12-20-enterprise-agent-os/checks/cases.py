"""Use ORYH's state checker against Cognitive's two real HTTP/Supabase test paths.
Only isolated scenario records are observed. No changes to either source tree.
"""
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

assert __debug__, "Checks require Python assertions"
root = Path(__file__).resolve().parents[4]
core = root / "core"
upstream = Path(sys.argv[1]).resolve()
sys.path.insert(0, str(upstream))
from scripts.agent_eval import diff, state_checks

test_path = core / "cmd/cognitive/batch01_test.go"
source = test_path.read_text()
start = "initialB := dossier(b)"
end = 't.Logf("ASSET-A: FIN-A/DD-A one proposal.'
assert source.count(start) == 1 and source.count(end) == 1, "Inspect changed test before replay"
instrument = r"""
    samples, exportErr := json.Marshal([]operational.CaseDossier{studyA, initialB, dossier(a), dossier(b)})
    if exportErr != nil { t.Fatal(exportErr) }
    if exportErr = os.WriteFile(filepath.Join(os.Getenv("COG_CASE_STUDY"), t.Name()+".json"), samples, 0600); exportErr != nil { t.Fatal(exportErr) }
"""
source = source.replace(start, "studyA := dossier(a)\n\t" + start).replace(end, instrument + end)


def state(records):
    # Keep the full dossier nested so that changes to timestamps and versions are visible, too.
    return {record["case"]["id"]: {"dossier": {"payload": record}} for record in records} | {
        "proposals": {p["id"]: p for record in records for p in record["proposals"] or []}
    }


def expected(case, untouched):
    return {
        "unchanged": [untouched],
        "changes": {"proposals": {"created": 1, "updated": 0, "deleted": 0}},
        "created": [{"table": "proposals", "match": {"case_id": case, "target_entity_id": "FIN-A"}}],
    }


with tempfile.TemporaryDirectory() as tmp:
    work = Path(tmp)
    probe = work / "observe.go"
    probe.write_text(source)
    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(test_path): str(probe)}}))
    scenarios = ["TestBatch01TwoCases", "TestBatch01TwoFacilities"]
    env = dict(os.environ, COG_CASE_STUDY=tmp)
    subprocess.run(["go", "test", "-overlay", str(overlay), "-count=1", "-run",
                    "^(" + "|".join(scenarios) + ")$", "./cmd/cognitive"], cwd=core, check=True, env=env)
    for name in scenarios:
        snapshots = json.loads((work / (name + ".json")).read_text())
        changes = diff(state(snapshots[:2]), state(snapshots[2:]))
        assert set(changes) == {"DD-A", "proposals"}
        ok = state_checks(expected("DD-A", "DD-B"), changes)
        # Same observed data, deliberately wrong expectations, never a forged provider response.
        wrong = state_checks(expected("DD-B", "DD-A"), changes)
        assert len(ok) == 5 and all(item["ok"] for item in ok)
        assert sum(not item["ok"] for item in wrong) == 2
        print(name, "5/5 expected checks passed. Swapping A/B failed two checks as required.")
