"""Use ORYH's real ASGI routes and SQL database, with local, disposable records only."""
import os
import sys
from pathlib import Path
from decimal import Decimal

assert __debug__, "Checks require Python assertions"
base = Path(sys.argv[1]).resolve()
os.chdir(base)
sys.path[:0] = [str(base / "tests"), str(base)]
from conftest import make_client, provision_tenant, create
from scripts.agent_eval import diff, state_checks

with make_client([]) as client:
    tenant = provision_tenant(client, company_name="Study", email="study@research.example")
    headers = {"X-API-Key": tenant["plain_text_api_key"]}

    def call(verb, path, expected=200, **kwargs):
        response = client.request(verb, "/api/v1/" + path, headers=headers, **kwargs)
        assert response.status_code == expected, (verb, path, response.status_code, response.text[:160])
        if expected < 400:
            return response.json()["data"]

    emp = create(client, headers, "employees", name="Sales")
    customer = create(client, headers, "customers", name="First buyer")
    product = create(client, headers, "products", name="Annual plan", list_price=100000)
    scope = {"kind": "approval_flow", "object_type": "sales_quotation"}

    def post_rule(when, reviewer):
        body = "If the discount exceeds 15%, request review by " + reviewer + "."
        return call("POST", "business-rules/publish", 201, json={
            **scope, "body": body, "effective_from": when
        })["current"]

    def versions(when):
        rows = call("GET", "business-rules", params={**scope, "in_force_on": when})
        return sorted(r["version"] for r in rows)

    def quote(label, date, price):
        row = create(client, headers, "sales-quotations", employee_id=emp["id"],
                     customer_id=customer["id"], title=label, quote_date=date,
                     valid_until="2026-12-31")
        line = create(client, headers, "sales-quotation-items", quotation_id=row["id"],
                      product_id=product["id"], quantity=1, unit_price=price)
        assert line["list_price_snapshot"] == 100000
        return row["id"]

    def read(qid):
        detail = call("GET", "sales-quotations/" + qid + "/detail")
        return {"status": detail["quotation"]["status"], "computed_total": detail["computed_total"],
                "approval_records": detail["approval_records"]}

    def submit(qid):
        return call("POST", "sales-quotations/" + qid + "/submit", json={})

    v1 = post_rule("2026-01-01", "sales director")
    a = quote("A", "2026-06-30", 84000)
    assert submit(a)["status"] == "submitted"
    before = read(a)
    v2 = post_rule("2026-07-01", "duty director")
    b = quote("B", "2026-07-01", 85000)
    assert submit(b)["status"] == "submitted"
    assert submit(b)["status"] == "submitted"
    aa, bb = read(a), read(b)
    assert v1["version"] == 1 and v2["version"] == 2
    assert versions("2026-06-30") == [1] and versions("2026-07-01") == [2]
    print("Effective approval flows by date", versions("2026-06-30"), versions("2026-07-01"))
    for row in (aa, bb):
        discount = 100 * (1 - Decimal(str(row["computed_total"])) / Decimal(100000))
        actions = [r["action"] for r in row["approval_records"]]
        print("Discount", discount, "status", row["status"], "actions", actions)
        assert row["status"] == "submitted" and actions == ["submitted"]
    assert aa["computed_total"] == 84000 and bb["computed_total"] == 85000
    unassigned = call("GET", "sales-quotations", params={"status": "submitted", "without_open_todo": "true"})
    assert {r["id"] for r in unassigned} == {a, b}
    print("Submitted without open todo", len(unassigned))
    # Check the effect on the earlier quote separately, including more than just the text of the reply.
    checks = state_checks({"no_writes": True}, diff({"quotes": {a: before}}, {"quotes": {a: aa}}))
    assert checks and all(c["ok"] for c in checks)
    print("A unchanged on three fields", checks[0]["ok"])
    # Choose a reviewer explicitly. No agent, no automated routing.
    reviewer = create(client, headers, "employees", name="Sales director")
    task = create(client, headers, "todos", employee_id=reviewer["id"],
                  entity_type="sales_quotation", entity_id=a, title="Review A",
                  metadata={"rule_code": v1["code"], "rule_version": v1["version"]})
    remaining = call("GET", "sales-quotations", params={"status": "submitted", "without_open_todo": "true"})
    assert [item["id"] for item in remaining] == [b]
    v3 = post_rule("2026-07-01", "regional director")
    assert v3["version"] == 3
    same_day = versions("2026-07-01")
    print("Versions returned after a second publication on July 1", same_day)
    assert same_day == [3]
    tasks = call("GET", "todos", params={"entity_type": "sales_quotation", "entity_id": a})
    assert len(tasks) == 1 and tasks[0]["id"] == task["id"]
    assert tasks[0]["employee_id"] == reviewer["id"]
    assert tasks[0]["metadata"]["rule_version"] == 1
    print("A still cites v1, original reviewer. B only in unassigned queue before v3.")

    # One effective version, one date, one customer and the same product on both sides of 15%.
    boundary = set()
    for price in (85001, 85000, 84999):
        qid = quote("Boundary " + str(price), "2026-07-02", price)
        assert versions("2026-07-02") == [3]
        assert submit(qid)["status"] == "submitted"
        row = read(qid)
        assert row["computed_total"] == price
        assert [r["action"] for r in row["approval_records"]] == ["submitted"]
        boundary.add(qid)
    queue = call("GET", "sales-quotations", params={"status": "submitted", "without_open_todo": "true"})
    assert len(boundary) == 3 and {r["id"] for r in queue} == boundary | {b}
    print("July 2 v3 only: 85001, 85000, 84999 all submitted without an open todo")
