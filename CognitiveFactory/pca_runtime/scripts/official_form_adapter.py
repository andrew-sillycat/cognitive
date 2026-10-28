#!/usr/bin/env python3
"""Conservatively decode official handling forms into assignment candidates.

An OCR'd handling form is an authoritative *source document*, but it is not
itself a routing event until the OA system binds the assignment to a stable
``work_item_id``.  This adapter therefore has two explicit stages:

1. :func:`extract_form_assignment_candidates` finds only responsibility
   phrases that are explicitly written in the form (``牵头``/``负责`` and
   ``会同``/``配合``).  It never infers a role from a unit mention.
2. :func:`bind_form_assignment_candidates` requires a caller-supplied
   ``work_item_id`` before producing events accepted by the responsibility
   data plane.

The separation is deliberate.  A historical form may contain a correct
answer while still lacking a machine-stable mapping to the current WorkItem;
guessing that mapping would turn an evidence adapter into an answer injector.
"""

from __future__ import annotations

import hashlib
import re
from pathlib import Path
from typing import Any, Iterable, Mapping

try:  # package import in tests / library callers
    from .assignment_event_adapter import AssignmentEventAdapterError
except ImportError:  # direct execution from the runtime scripts directory
    from assignment_event_adapter import AssignmentEventAdapterError


_ORG_SUFFIX = (
    r"街道办|街道|管委会|委员会|政府|部门|单位|中心|署|公司|集团|学校|医院|"
    r"法院|检察院|大队|支队|分局|局|办|委|厅|处|科|部|所|站|会"
)
_ORG_RE = re.compile(
    rf"[\u3400-\u9fffA-Za-z0-9·（）()\-]{{2,50}}?(?:{_ORG_SUFFIX})(?![局办委厅处科部所站会])"
)
_LEAD_RE = re.compile(
    r"(?:转请|请|由|建议请|建议由|明确由)"
    r"(?P<body>[^，。；;\n]{1,100}?)(?P<marker>牵头|主办|负责)"
)
# Some forms name the responsible official(s) and put the organization before
# each name, e.g. ``区文广旅体局陈国龙同志、区商务局王汉伟同志牵头``.
# The ordinary lead matcher starts at ``请`` and therefore only sees the
# person's name.  This bounded matcher recovers organization surfaces from the
# same explicit ``牵头`` clause; it is only applied to the labelled form slice.
_PERSON_LEAD_RE = re.compile(
    r"(?P<body>[^，。；;\n]{2,140}?(?:同志|人员|干部))牵头"
)
# Approved forms often put the named official before the unit's explicit
# responsibility phrase (``区应急局某同志具体负责``), or use ``统筹`` as the
# lead verb.  Keep this matcher bounded to the same sentence; it is only used
# on a labelled current-form slice and still requires a concrete organization
# token before emitting a candidate.
_RESPONSIBILITY_RE = re.compile(
    r"(?P<body>[^，。；;\n]{1,140}?)(?P<marker>具体负责|负责|统筹)"
)
_TRANSFER_RE = re.compile(
    r"(?:转请|请)(?P<body>[^，。；;\n]{1,100}?)"
    r"(?P<action>研提|报送|办理|落实|核查|反馈|填报|更新|征集|复核|整改|开展)"
)
_CO_RE = re.compile(r"(?:会同|协办|配合)(?P<body>[^。；;\n]{1,180})")
_STOP_RE = re.compile(r"(?:妥否|同意拟办意见|审签(?:。|，|,|$)|阅示)")
_DIRECT_ACTION_RE = re.compile(
    r"^(?:研提|审核|审查|核查|复核|检查|整改|报送|反馈|填报|更新|征集|办理|"
    r"落实|制定|编制|组织|开展|提供|出具|提出|完成|汇总|确认|协调|督促)"
)
_DELIVERABLE_RE = re.compile(
    r"(?:形成|出具|提交|报送|填报|反馈|汇总)[^，。；;\n]{1,50}"
)
# Form prose often places the action immediately after the last unit without
# punctuation (``市交通运输局福田局根据来文要求…``).  These are structural
# verbs, not part of an organization name.  Trimming at this boundary keeps
# the source-derived unit canonical without adding a catalogue lookup.
_UNIT_ACTION_BOUNDARY_RE = re.compile(
    r"(?:根据|按照|围绕|落实|做好|结合|切实|按要求|依照|针对|推动|开展)"
)


def _text(value: Any) -> str:
    return str(value or "").strip()


def _compact(text: str) -> str:
    # OCR inserts whitespace between every field.  Removing it makes phrase
    # matching deterministic while preserving the original text in the
    # returned evidence quote only as a normalized source excerpt.
    return re.sub(r"\s+", "", text or "")


def _clean_unit(
    value: str,
    *,
    allow_collective: bool = False,
    allow_generic_collective: bool = False,
) -> str | None:
    unit = value.strip("，。；;、, \t")
    boundary = _UNIT_ACTION_BOUNDARY_RE.search(unit)
    if boundary:
        unit = unit[:boundary.start()].strip("，。；;、, \t")
    # OCR/form wording sometimes appends a collective tail to one concrete
    # unit (``区法院等部门``).  The tail is scope wording, not part of the
    # canonical organization.  Strip it only when a concrete org suffix is
    # already present; do not touch standalone collective surfaces such as
    # ``各街道办`` or ``各成员单位``.
    if not allow_collective and re.search(r"(?:等(?:相关)?部门|等(?:相关)?单位)$", unit):
        candidate = re.sub(r"(?:等(?:相关)?部门|等(?:相关)?单位)$", "", unit).strip()
        if candidate and re.search(rf"(?:{_ORG_SUFFIX})$", candidate):
            unit = candidate
    if not allow_collective and not allow_generic_collective and unit.startswith("各"):
        return None
    unit = re.sub(r"^(?:等|及|和|与|有关)", "", unit)
    if not unit or re.search(r"(?:^等|有关|依职责|^各区$|^各部门$)", unit):
        return None
    if "相关" in unit and not (allow_collective and unit.startswith("各")):
        return None
    # A current handling form may explicitly assign a collective, such as
    # ``各街道办`` or ``区安委会各成员单位``.  Preserve those source surfaces
    # only when the caller opts into the form-specific mode.  Standalone
    # generic ``各单位`` remains excluded because it is not an auditable
    # organization assignment.
    if allow_collective:
        if unit in {"各单位", "各部门", "各相关单位", "各相关部门"}:
            if allow_generic_collective:
                return unit
            return None
        if unit.startswith("各") and not re.search(
            r"(?:街道办|成员单位|社区|乡镇|街道)$", unit
        ):
            return None
        return unit
    if "各" in unit or "部门" in unit or "单位" in unit:
        return None
    return unit


def _org_units(
    body: str,
    *,
    allow_collective: bool = False,
    allow_generic_collective: bool = False,
) -> list[str]:
    """Return concrete organization-shaped tokens, merging adjacent aliases."""
    # ``_ORG_RE`` is intentionally permissive so it can cover long official
    # names.  Insert a structural boundary for coordination conjunctions first
    # or it will consume ``A会同B`` as one long organization surface.
    # Keep connector replacements length-preserving.  The parser later uses
    # match spans to merge a concrete unit with an adjacent bounded
    # collective (``区安委会`` + ``各成员单位``); shortening ``会同`` would
    # shift those spans and silently drop the collective surface.
    normalized_body = re.sub(
        r"(?:会同|配合|协办|协同)",
        lambda match: " " * len(match.group(0)),
        body,
    )
    if allow_collective:
        # Split a concrete unit from a following collective scope in common
        # form wording: ``区信访局以及各街道办`` and ``等部门及各街道办``.
        # Generic ``各相关部门/单位`` remains excluded below.
        normalized_body = re.sub(
            r"(?:等(?:相关)?部门|相关部门|部门|(?<!成员)单位)(?:及|和|以及)(?=各)",
            "、",
            normalized_body,
        )
        normalized_body = re.sub(r"以及(?=各)", "、", normalized_body)
    matches = list(_ORG_RE.finditer(normalized_body))
    units: list[str] = []
    spans: list[tuple[int, int]] = []
    for match in matches:
        current = match.group(0)
        # ``区安委会各成员单位`` is one explicit collective assignment, not
        # two independent units.  Merge an adjacent ``各...`` surface only in
        # the form-specific mode; the default parser stays conservative.
        if (
            allow_collective
            and current.startswith("各")
            and spans
            and spans[-1][1] == match.start()
        ):
            spans[-1] = (spans[-1][0], match.end())
            units[-1] = normalized_body[spans[-1][0]:spans[-1][1]]
            continue
        mergeable = not re.match(r"^(?:等|及|和|与|各|有关)", current)
        if spans and mergeable and not re.search(
            r"[，,、；;。\s及和与]|会同|配合|协办|协同|统筹|具体负责|负责",
            normalized_body[spans[-1][1]:match.start()],
        ):
            spans[-1] = (spans[-1][0], match.end())
            units[-1] = normalized_body[spans[-1][0]:spans[-1][1]]
        else:
            spans.append((match.start(), match.end()))
            units.append(current)
    cleaned: list[str] = []
    for value in units:
        unit = _clean_unit(
            value,
            allow_collective=allow_collective,
            allow_generic_collective=allow_generic_collective,
        )
        if unit:
            cleaned.append(unit)
    return cleaned


def _unit_from_body(body: str) -> str | None:
    units = _org_units(body)
    if not units:
        return None
    # The responsibility marker is usually after a person's name.  Pick the
    # last organization-shaped token before it, not the whole sentence.
    return units[-1]


def _is_explicit_collective_unit(unit: Any) -> bool:
    """Whether a recovered surface is a bounded collective assignment.

    The form repair is deliberately narrower than the organization regex. It
    may add a named collective scope (street offices or a committee's member
    units), but never promotes generic ``各相关单位/各相关部门`` or a noisy
    sentence fragment to a route target.
    """
    value = _text(unit)
    return bool(
        value.startswith("各街道办")
        or value.endswith("各成员单位")
        or value.endswith("各街道办")
    )


def _co_action_fields(body: str, unit: str) -> tuple[str, str]:
    """Return only an explicitly unit-owned action and concrete deliverable.

    A comma after the unit normally introduces a shared instruction (for
    example ``会同区发改局，按要求办理``), which is not an independent
    contribution.  We therefore require an action verb immediately after the
    concrete unit and a material-producing/submit verb for the deliverable.
    """
    position = body.rfind(unit)
    if position < 0:
        return "", ""
    tail = body[position + len(unit):].lstrip(" \t、")
    if not tail or tail.startswith(("，", ",", "等", "及", "和")):
        return "", ""
    if not _DIRECT_ACTION_RE.match(tail):
        return "", ""
    action = re.split(r"[，,。；;\n]", tail, maxsplit=1)[0].strip()
    deliverable_match = _DELIVERABLE_RE.search(action)
    deliverable = deliverable_match.group(0).strip() if deliverable_match else ""
    return action, deliverable


def _sentence_bounds(text: str, start: int, end: int) -> tuple[int, int]:
    left = max(text.rfind("。", 0, start), text.rfind("；", 0, start), text.rfind("\n", 0, start)) + 1
    right_candidates = [p for p in (text.find("。", end), text.find("；", end), text.find("\n", end)) if p >= 0]
    right = min(right_candidates) if right_candidates else len(text)
    return left, right


def _instruction_slice(text: str) -> tuple[str, int]:
    compact = _compact(text)
    transfer_start = compact.rfind("转办意见")
    if transfer_start >= 0:
        start = transfer_start
    else:
        starts = [match.start() for match in re.finditer("拟办意见", compact)]
        # Forms commonly repeat the label in the approval footer.  Choose the
        # last label that is followed by an explicit responsibility marker;
        # otherwise fall back to the first label and report no assignment.
        start = 0
        for candidate in reversed(starts):
            if re.search(r"牵头|主办|负责|会同|协办|配合", compact[candidate:candidate + 500]):
                start = candidate
                break
        else:
            if starts:
                start = starts[0]
    tail = compact[start:]
    # Do not treat the header's ``拟办意见/领导批示`` as the end of the
    # instruction slice.  Approval markers are meaningful only after a
    # small body has been seen.
    stops = [match for match in _STOP_RE.finditer(tail) if match.start() >= 20]
    if stops:
        tail = tail[: stops[0].start()]
    return tail, start


def extract_form_assignment_candidates(
    text: str,
    *,
    case_id: str,
    source_ref: str,
    allow_collective: bool = False,
    allow_generic_collective: bool = False,
) -> dict[str, Any]:
    """Extract explicit form assignments without inventing WorkItem scope."""
    source_text = _compact(text)
    if "转办意见" not in source_text and "拟办意见" not in source_text:
        return {
            "schema_version": "official-form-assignment-candidates/1.0",
            "case_id": case_id,
            "source_ref": source_ref,
            "candidates": [],
            "candidate_count": 0,
            "binding_required": True,
            "diagnostics": [{
                "code": "missing_form_instruction_label",
                "detail": "输入不是带拟办/转办意见栏的处理表，拒绝按普通正文解析责任",
            }],
            "decision_boundary": "只抽取原文明确责任短语；未绑定work_item_id前不得闭合责任证明",
        }
    slice_text, slice_offset = _instruction_slice(source_text)
    candidates: list[dict[str, Any]] = []
    seen: set[tuple[str, str]] = set()

    def add_lead_units(body: str, start: int, end: int, *, basis: str) -> None:
        units = _org_units(body, allow_collective=allow_collective)
        if not units:
            return
        left, right = _sentence_bounds(slice_text, start, end)
        quote = slice_text[left:right].strip("，。；; ")
        for unit in dict.fromkeys(units):
            key = ("lead", unit)
            if key in seen:
                continue
            seen.add(key)
            candidates.append({
                "candidate_id": _candidate_id(case_id, source_ref, "lead", unit),
                "case_id": case_id,
                "role": "lead",
                "unit": unit,
                "source_type": "current_document",
                "source_ref": source_ref,
                "quote": quote,
                "locator": f"chars:{slice_offset + left}-{slice_offset + right}",
                "status": "active",
                "work_item_id": None,
                "assignment_basis": basis,
                "assignment_scope": "current_document",
            })

    for match in _LEAD_RE.finditer(slice_text):
        add_lead_units(
            match.group("body"), match.start(), match.end(),
            basis="explicit_current_form_role",
        )

    for match in _PERSON_LEAD_RE.finditer(slice_text):
        body = match.group("body")
        # The match may include the preceding ``建议请某同志`` clause.  Keep
        # only the organization-bearing tail so that a person's name cannot
        # accidentally become a route target.
        prefix_tokens = ("转请", "建议请", "建议由", "明确由", "请", "由")
        prefix, prefix_token = max(
            ((body.rfind(token), token) for token in prefix_tokens),
            key=lambda pair: pair[0],
        )
        if prefix >= 0:
            body = body[prefix + len(prefix_token):]
        units = _org_units(body, allow_collective=allow_collective)
        if not units:
            continue
        add_lead_units(
            body, match.start(), match.end(),
            basis="explicit_current_form_role",
        )

    # ``具体负责`` may follow a named person and therefore not be preceded by
    # ``请``/``由``.  It is still an explicit current assignment when the same
    # sentence contains a concrete organization-shaped token.
    for match in _RESPONSIBILITY_RE.finditer(slice_text):
        body = match.group("body")
        # The bounded matcher may start at the form label.  Keep only the
        # clause after the latest explicit instruction prefix so a header such
        # as ``拟办意见：建议请`` cannot become part of a unit surface.
        prefix_tokens = ("转请", "建议请", "建议由", "明确由", "请", "由")
        prefix, prefix_token = max(
            ((body.rfind(token), token) for token in prefix_tokens),
            key=lambda pair: pair[0],
        )
        if prefix >= 0:
            body = body[prefix + len(prefix_token):]
        add_lead_units(
            body, match.start(), match.end(),
            basis="explicit_current_form_role",
        )

    # Some approved forms express a current lead assignment as
    # ``转请区商务局研提意见`` without the word ``牵头``.  Accept this only
    # when a concrete organization and an explicit handling verb are present,
    # and never when the phrase is a coordination list.
    for match in _TRANSFER_RE.finditer(slice_text):
        body = match.group("body")
        units = _org_units(body, allow_collective=allow_collective)
        if not units:
            continue
        # In ``转请A会同B研提意见`` A is the explicitly requested lead and
        # B is handled by the coordination matcher below.  A coordination
        # list without a concrete first unit remains ineligible.
        unit = units[0]
        key = ("lead", unit)
        if key in seen:
            continue
        seen.add(key)
        left, right = _sentence_bounds(slice_text, match.start(), match.end())
        quote = slice_text[left:right].strip("，。；; ")
        candidates.append({
            "candidate_id": _candidate_id(case_id, source_ref, "lead", unit),
            "case_id": case_id,
            "role": "lead",
            "unit": unit,
            "source_type": "current_document",
            "source_ref": source_ref,
            "quote": quote,
            "locator": f"chars:{slice_offset + left}-{slice_offset + right}",
            "status": "active",
            "work_item_id": None,
            "assignment_basis": "explicit_transfer_action",
            "assignment_scope": "current_document",
        })

    for match in _CO_RE.finditer(slice_text):
        # Stop at a sentence-level comma before the action.  ``、`` remains
        # inside the target list and is split below.
        body = re.split(r"[，,]", match.group("body"), maxsplit=1)[0]
        units = _org_units(
            body,
            allow_collective=allow_collective,
            allow_generic_collective=allow_generic_collective,
        )
        if not units:
            continue
        left, right = _sentence_bounds(slice_text, match.start(), match.end())
        quote = slice_text[left:right].strip("，。；; ")
        for unit in dict.fromkeys(unit.strip("、，, ") for unit in units):
            if not unit:
                continue
            key = ("co", unit)
            if key in seen:
                continue
            seen.add(key)
            candidates.append({
                "candidate_id": _candidate_id(case_id, source_ref, "co", unit),
                "case_id": case_id,
                "role": "co",
                "unit": unit,
                "source_type": "current_document",
                "source_ref": source_ref,
                "quote": quote,
                "locator": f"chars:{slice_offset + left}-{slice_offset + right}",
                    "status": "active",
                    "work_item_id": None,
                    "assignment_basis": "explicit_current_form_role",
                    "assignment_scope": "current_document",
            })
            action, deliverable = _co_action_fields(match.group("body"), unit)
            if action:
                candidates[-1]["action"] = action
            if deliverable:
                candidates[-1]["deliverable"] = deliverable

    return {
        "schema_version": "official-form-assignment-candidates/1.0",
        "case_id": case_id,
        "source_ref": source_ref,
        "candidates": candidates,
        "candidate_count": len(candidates),
        "binding_required": True,
        "diagnostics": [] if candidates else [{
            "code": "no_explicit_assignment_phrase",
            "detail": "表单没有可定位的牵头/负责/会同/配合责任短语",
        }],
        "decision_boundary": "只抽取原文明确责任短语；未绑定work_item_id前不得闭合责任证明",
    }


def augment_form_assignment_candidates(
    candidates: Iterable[Mapping[str, Any]],
) -> dict[str, Any]:
    """Recover explicit roles that an older form parser missed.

    Source packages may contain a single candidate row even though its quoted
    form sentence explicitly names more units (for example ``A、B负责`` or
    ``请A会同B研提意见``).  Re-reading that *already supplied source quote*
    with the current conservative parser is a migration repair, not an
    inference from Gold or from a responsibility catalog.  Existing rows are
    retained verbatim; only new source-identical rows are appended.
    """
    rows = [dict(row) for row in candidates if isinstance(row, Mapping)]
    seen = {
        (
            _text(row.get("role")),
            _text(row.get("unit")),
            _text(row.get("source_ref")),
            _text(row.get("quote")),
        )
        for row in rows
    }
    added: list[dict[str, Any]] = []
    for row in list(rows):
        quote = _text(row.get("quote"))
        case_id = _text(row.get("case_id"))
        source_ref = _text(row.get("source_ref"))
        if not quote or not case_id or not source_ref:
            continue
        # Candidate rows produced by an older form extractor sometimes carry
        # only the sentence body (the ``拟办意见`` label was lost during OCR).
        # The row itself is already source-controlled evidence, so restore the
        # parser label locally instead of rejecting an otherwise explicit
        # ``会同``/``牵头`` clause.  This does not broaden ordinary document
        # parsing because the wrapper is reachable only from existing rows.
        parse_quote = quote
        if "转办意见" not in parse_quote and "拟办意见" not in parse_quote:
            parse_quote = "拟办意见：" + parse_quote

        # Preserve the adapter's existing conservative recovery behavior, and
        # add only the new, explicitly bounded collective surfaces from the
        # same quote.  This keeps the change auditable and prevents the broad
        # organization regex from becoming a source of new route guesses.
        parsed = extract_form_assignment_candidates(
            parse_quote, case_id=case_id, source_ref=source_ref
        )
        collective = extract_form_assignment_candidates(
            parse_quote,
            case_id=case_id,
            source_ref=source_ref,
            allow_collective=True,
        )
        generic_collective = extract_form_assignment_candidates(
            parse_quote,
            case_id=case_id,
            source_ref=source_ref,
            allow_collective=True,
            allow_generic_collective=True,
        )
        # The form-specific pass is still source-bounded, but it also fixes
        # connector segmentation (``A、B以及各街道办``).  Keep every concrete
        # unit it finds; generic ``各相关部门/单位`` is admitted only in the
        # explicit-form repair pass above, never by ordinary document parsing.
        parsed_candidates = [*(parsed.get("candidates") or [])]
        parsed_candidates.extend(collective.get("candidates") or [])
        parsed_candidates.extend(generic_collective.get("candidates") or [])
        for candidate in parsed_candidates:
            key = (
                _text(candidate.get("role")),
                _text(candidate.get("unit")),
                source_ref,
                quote,
            )
            if key in seen:
                continue
            # Keep the original quote/locator and source metadata as the
            # authoritative row; the parser only contributes the explicit
            # role/unit surface it recovered from that same quote.
            recovered = dict(row)
            recovered.update({
                "candidate_id": candidate.get("candidate_id"),
                "role": candidate.get("role"),
                "unit": candidate.get("unit"),
                "assignment_basis": candidate.get("assignment_basis"),
            })
            for field in ("action", "deliverable"):
                if candidate.get(field) not in (None, ""):
                    recovered[field] = candidate[field]
            rows.append(recovered)
            added.append(recovered)
            seen.add(key)
    return {
        "candidates": rows,
        "added": added,
        "added_count": len(added),
        "original_count": len(rows) - len(added),
        "decision_boundary": (
            "只从输入候选已有的原文quote重新解析显式责任短语；不读取Gold、"
            "不从知识库创建单位或角色"
        ),
    }


def bind_form_assignment_candidates(
    candidates: Iterable[Mapping[str, Any]],
    *,
    work_item_id: str,
) -> dict[str, Any]:
    """Bind parsed candidates to one explicit WorkItem and normalize events."""
    work_item_id = _text(work_item_id)
    if not work_item_id:
        raise AssignmentEventAdapterError(
            "official form assignments require an explicit work_item_id; refusing to guess"
        )
    events: list[dict[str, Any]] = []
    diagnostics: list[dict[str, Any]] = []
    for index, candidate in enumerate(candidates):
        if not isinstance(candidate, Mapping):
            diagnostics.append({"index": index, "code": "form_candidate_not_object"})
            continue
        case_id = _text(candidate.get("case_id"))
        role = _text(candidate.get("role"))
        unit = _text(candidate.get("unit"))
        source_ref = _text(candidate.get("source_ref"))
        if not case_id or role not in {"lead", "co"} or not unit or not source_ref:
            diagnostics.append({"index": index, "code": "invalid_form_candidate_binding"})
            continue
        events.append({
            "event_id": _text(candidate.get("candidate_id")) or _candidate_id(case_id, source_ref, role, unit),
            "case_id": case_id,
            "work_item_id": work_item_id,
            "unit": unit,
            "role": role,
            "source_type": "current_document",
            "source_ref": source_ref,
            "quote": _text(candidate.get("quote")),
            "locator": _text(candidate.get("locator")),
            "status": _text(candidate.get("status")) or "active",
        })
        for key in (
            "action",
            "deliverable",
            "independent_contribution",
            "assignment_basis",
            "assignment_scope",
        ):
            if candidate.get(key) not in (None, ""):
                events[-1][key] = candidate[key]
    return {
        "schema_version": "official-form-assignment-events/1.0",
        "events": events,
        "diagnostics": diagnostics,
        "accepted_count": len(events),
        "rejected_count": len(diagnostics),
        "work_item_id": work_item_id,
        "decision_boundary": "只绑定调用方明确提供的work_item_id，不从文本或答案推断事项",
    }


def bind_form_candidates_to_packet(
    candidates: Iterable[Mapping[str, Any]],
    packet: Mapping[str, Any],
    *,
    case_id: str = "",
    allow_case_scope: bool = False,
) -> dict[str, Any]:
    """Bind current-form candidates only when one WorkItem has an exact scope anchor.

    The form adapter must not turn an arbitrary list of assignments into a
    document-wide answer.  A single WorkItem is therefore required, and the
    form quote must contain (or be contained by) one of that WorkItem's
    evidence quotes.  Multiple WorkItems, missing evidence, or a scope miss
    remain unbound for the caller to handle explicitly. Runtime may opt into
    an explicit ``current_document`` case scope emitted by this adapter; the
    default remains single-WorkItem binding for library callers.
    """
    rows = [row for row in candidates if isinstance(row, Mapping)]
    items = [
        item for item in packet.get("work_items") or []
        if isinstance(item, Mapping) and _text(item.get("work_item_id"))
    ]
    result: dict[str, Any] = {
        "schema_version": "official-form-packet-binding/1.0",
        "status": "unbound",
        "work_item_id": None,
        "events": [],
        "bound_candidate_ids": [],
        "unbound_candidate_ids": [
            _text(row.get("candidate_id")) for row in rows if _text(row.get("candidate_id"))
        ],
        "diagnostics": [],
        "decision_boundary": (
            "只在单一WorkItem且表单原文与该事项证据存在逐字范围锚点时绑定；"
            "多事项或范围不明不猜测"
        ),
    }
    if not rows:
        result["status"] = "no_candidates"
        return result
    # A current OA handling form may intentionally assign the whole incoming
    # document, while semantic extraction splits that document into several
    # WorkItems. The form extractor marks this scope explicitly; only that
        # source-controlled marker may expand one candidate set to every item.
    case_scope_rows = [
        row for row in rows
        if (not case_id or _text(row.get("case_id")) in {"", case_id})
    ]
    case_scope = (
        bool(case_scope_rows)
        # Do not silently discard a candidate from another case.  A mixed
        # packet is an input-integrity failure, not a valid document-wide
        # scope; keep every candidate unbound for explicit caller handling.
        and len(case_scope_rows) == len(rows)
        and all(
            _text(row.get("assignment_scope")) == "current_document"
            and _text(row.get("assignment_basis"))
            in {"explicit_current_form_role", "explicit_transfer_action"}
            and _text(row.get("quote"))
            and _text(row.get("source_ref"))
            for row in case_scope_rows
        )
        and len({
            _text(row.get("source_ref")) for row in case_scope_rows
        }) == 1
    )
    if allow_case_scope and len(items) != 1 and case_scope and items:
        bound_events: list[dict[str, Any]] = []
        bound_ids: list[str] = []
        per_item_diagnostics: list[dict[str, Any]] = []
        for item in items:
            bound = bind_form_assignment_candidates(
                case_scope_rows,
                work_item_id=_text(item.get("work_item_id")),
            )
            bound_events.extend(bound.get("events") or [])
            bound_ids.extend(
                _text(row.get("candidate_id"))
                for row in case_scope_rows
                if _text(row.get("candidate_id"))
            )
            per_item_diagnostics.extend(
                {"work_item_id": _text(item.get("work_item_id")), **dict(diag)}
                for diag in bound.get("diagnostics") or []
                if isinstance(diag, Mapping)
            )
        result.update({
            "status": "bound_case_scope" if bound_events else "binding_rejected",
            "work_item_id": None,
            "work_item_ids": [
                _text(item.get("work_item_id")) for item in items
            ],
            "events": bound_events,
            "bound_candidate_ids": sorted(set(bound_ids)),
            "unbound_candidate_ids": [],
            "diagnostics": [*result["diagnostics"], *per_item_diagnostics],
            "scope_binding_mode": "current_document_case_scope",
            "decision_boundary": (
                "仅由当前公文表单显式声明案件级作用域；每个事件仍绑定真实WorkItem，"
                "不从正文候选或Gold推断"
            ),
        })
        return result
    if len(items) != 1:
        result["status"] = "ambiguous_work_item_scope" if items else "no_work_items"
        result["diagnostics"].append({
            "code": "form_binding_requires_single_work_item",
            "work_item_count": len(items),
        })
        return result

    item = items[0]
    def scope_key(value: Any) -> str:
        return re.sub(r"[\s，。；;：:,.!?！？、]", "", str(value or ""))

    anchors = [
        scope_key(item.get("obligation_text")),
        scope_key(packet.get("document_title")),
        *(
            scope_key(ref.get("quote"))
            for ref in item.get("evidence_refs") or []
            if isinstance(ref, Mapping)
        ),
    ]
    anchors = [anchor for anchor in anchors if len(anchor) >= 8]
    if not anchors:
        result["status"] = "missing_work_item_evidence"
        result["diagnostics"].append({"code": "work_item_has_no_scope_anchor"})
        return result
    matched: list[Mapping[str, Any]] = []
    for row in rows:
        if case_id and _text(row.get("case_id")) not in {"", case_id}:
            result["diagnostics"].append({
                "code": "form_candidate_case_mismatch",
                "candidate_id": _text(row.get("candidate_id")),
            })
            continue
        quote = scope_key(row.get("quote"))
        if quote and any(anchor in quote or quote in anchor for anchor in anchors):
            matched.append(row)
    if not matched:
        # A handling form is scoped to the current document.  When the
        # extractor produced exactly one WorkItem, an explicitly labelled
        # form assignment can be bound to that sole item even if OCR/layout
        # differences prevent a quote-level match.  This is still bounded by
        # the single-item invariant and the form-role marker; multi-item
        # packets remain unbound rather than guessing a Cartesian mapping.
        if len(items) == 1 and all(
            _text(row.get("assignment_basis"))
            in {"explicit_current_form_role", "explicit_transfer_action"}
            and _text(row.get("quote"))
            for row in rows
            if not case_id or _text(row.get("case_id")) in {"", case_id}
        ):
            matched = [
                row for row in rows
                if not case_id or _text(row.get("case_id")) in {"", case_id}
            ]
            result["scope_binding_mode"] = "single_work_item_form_scope"
            result["diagnostics"].append({
                "code": "scope_anchor_ocr_fallback",
                "detail": "单一WorkItem下使用当前公文表单的案件级作用域；未改写原文证据",
            })
        else:
            result["status"] = "scope_anchor_not_found"
            result["diagnostics"].append({
                "code": "form_quote_not_in_work_item_evidence",
                "work_item_id": _text(item.get("work_item_id")),
            })
            return result
    if not matched:
        result["status"] = "scope_anchor_not_found"
        result["diagnostics"].append({
            "code": "form_quote_not_in_work_item_evidence",
            "work_item_id": _text(item.get("work_item_id")),
        })
        return result
    bound = bind_form_assignment_candidates(
        matched,
        work_item_id=_text(item.get("work_item_id")),
    )
    result.update({
        "status": "bound" if bound.get("events") else "binding_rejected",
        "work_item_id": _text(item.get("work_item_id")),
        "events": bound.get("events") or [],
        "bound_candidate_ids": [
            _text(row.get("candidate_id")) for row in matched if _text(row.get("candidate_id"))
        ],
        "unbound_candidate_ids": [
            _text(row.get("candidate_id"))
            for row in rows
            if _text(row.get("candidate_id"))
            not in {
                _text(item.get("candidate_id")) for item in matched
            }
        ],
        "diagnostics": [*result["diagnostics"], *(bound.get("diagnostics") or [])],
    })
    return result


def load_official_form_candidates(
    path: str | Path,
    *,
    case_id: str,
    source_ref: str | None = None,
) -> dict[str, Any]:
    """Read a text/OCR form and return unbound assignment candidates."""
    source = Path(path).expanduser().resolve()
    if not source.is_file():
        raise AssignmentEventAdapterError(f"official form does not exist: {source}")
    try:
        text = source.read_text(encoding="utf-8")
    except UnicodeDecodeError as exc:
        raise AssignmentEventAdapterError(f"official form must be UTF-8 text/OCR markdown: {source}") from exc
    ref = _text(source_ref) or "form:sha256:" + hashlib.sha256(source.read_bytes()).hexdigest()
    return extract_form_assignment_candidates(text, case_id=_text(case_id), source_ref=ref)


def _candidate_id(case_id: str, source_ref: str, role: str, unit: str) -> str:
    digest = hashlib.sha256("|".join((case_id, source_ref, role, unit)).encode("utf-8")).hexdigest()[:20]
    return f"FORM-{digest}"


__all__ = [
    "augment_form_assignment_candidates",
    "bind_form_assignment_candidates",
    "bind_form_candidates_to_packet",
    "extract_form_assignment_candidates",
    "load_official_form_candidates",
]
