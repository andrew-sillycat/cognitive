"""Local Journey Studio build/replay adapter; no Harness or external actions.

The v0.3 editor supplies one goal, one guard and one outcome. Compile that
bounded contract to an explicit lifecycle, using the existing Factory,
JourneyStateMachine and ContextAssembler. Runtime inputs are local fixtures,
not authenticated business receipts. SQLite keeps artifacts separate from runs.
"""
from __future__ import annotations

import copy
import hashlib
import json
from pathlib import Path
import re
import sqlite3
from contextlib import contextmanager
from datetime import datetime, timezone
from uuid import uuid4

from ..factory import CognitiveFactory, InferenceMachineArtifact
from ..context.blocks import ContextBlock
from ..context.conditions import Condition
from ..journey.model import JourneyTemplate, StageDefinition, StepDefinition
from ..ontology.tbox import TBox
from ..packs.contract import IndustryPack, Glossary, SourceMappings


PROFILE = 'journey-studio-goal/1.0'
STATES = ('waiting_start', 'waiting_evidence', 'blocked', 'ready', 'succeeded', 'failed', 'cancelled')
TERMINAL = frozenset(STATES[-3:])
BLOCK_TYPES = frozenset(('journey', 'memory', 'knowledge', 'tool', 'rule_policy', 'workflow', 'glossary', 'response'))


def encoded(value):
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(',', ':'), allow_nan=False)


def digest(value):
    return hashlib.sha256(encoded(value).encode()).hexdigest()


def now():
    return datetime.now(timezone.utc).isoformat()


def required(value, name):
    if not isinstance(value, str) or not value.strip():
        raise ValueError(name + ' 必须填写')
    return value


def validate_condition(value):
    if value is None:
        return
    if not isinstance(value, dict):
        raise ValueError('条件必须为 JSON 对象或 null')
    for op in ('all', 'any'):
        if set(value) == {op} and isinstance(value[op], list) and value[op]:
            for child in value[op]:
                validate_condition(child)
            return
    if set(value) == {'not'} and value['not'] is not None:
        validate_condition(value['not'])
        return
    if (set(value) not in ({'path', 'equals'}, {'path', 'in'}) or
            not isinstance(value.get('path'), str) or not re.fullmatch(r'[A-Za-z]\w*(\.[A-Za-z]\w*)*', value['path'])):
        raise ValueError('条件仅支持 path/equals/in 和 all/any/not')
    values = value.get('in') if 'in' in value else [value['equals']]
    if not isinstance(values, list) or any(isinstance(x, (dict, list)) for x in values):
        raise ValueError('条件比较值必须为标量，in 必须为标量数组')


def predicate(value, facts):
    """The editor's three-valued scalar predicate, including not(unknown)."""
    if value is None:
        return True
    if 'all' in value or 'any' in value:
        op = 'all' if 'all' in value else 'any'
        parts = [predicate(c, facts) for c in value[op]]
        if op == 'all':
            return False if False in parts else None if None in parts else True
        return True if True in parts else None if None in parts else False
    if 'not' in value:
        result = predicate(value['not'], facts)
        return None if result is None else not result
    actual = facts
    for key in value['path'].split('.'):
        if not isinstance(actual, dict) or key not in actual:
            return None
        actual = actual[key]
    if actual is None:
        return None
    def same(a, b):
        if isinstance(a, bool) != isinstance(b, bool):
            return False
        return a == b
    return same(actual, value['equals']) if 'equals' in value else any(same(actual, v) for v in value['in'])


def prepare(workspace, journey_id):
    if not isinstance(workspace, dict) or workspace.get('schema') != 'journey-studio/0.3':
        raise ValueError('需要 Journey Studio 0.3 工作区')
    journeys, blocks = workspace.get('journeys'), workspace.get('blocks')
    if not isinstance(journeys, list) or not isinstance(blocks, list):
        raise ValueError('journeys / blocks 必须为数组')
    selected = [j for j in journeys if isinstance(j, dict) and j.get('id') == journey_id]
    if len(selected) != 1:
        raise ValueError('需要唯一的 Journey 定义')
    j = copy.deepcopy(selected[0])
    for key in ('id', 'version', 'name', 'goal', 'subject_type', 'owner_role', 'failure', 'cancellation', 'unknown_policy'):
        required(j.get(key), key)
    if j.get('status') != 'draft':
        raise ValueError('只能构建活动草稿')
    if not re.fullmatch(r'\d+\.\d+\.\d+', j['version']):
        raise ValueError('版本必须为 x.y.z')
    if j.get('relations'):
        raise ValueError('当前运行配置只支持独立 Journey；有协同关系时阻止构建，不忽略依赖')
    for key in ('trigger', 'success', 'guard'):
        if not isinstance(j.get(key), dict):
            raise ValueError(key + ' 结构缺失')
    for key in ('trigger', 'success'):
        required(j[key].get('event'), key + '.event')
        if j[key]['event'].startswith('engine.'):
            raise ValueError('engine.* 为运行控制事件保留名称')
    required(j['success'].get('description'), 'success.description')
    if j['trigger']['event'] == j['success']['event']:
        raise ValueError('当前配置要求启动事件与完成事件不同')
    for name, values in [('完成证据', j['success'].get('evidence')), ('定义来源', j.get('sources'))]:
        if not isinstance(values, list) or not values or any(not isinstance(x, str) or not x.strip() for x in values):
            raise ValueError(name + ' 必须为非空字符串数组')
    guard = j['guard']
    required(guard.get('source'), 'guard.source')
    if guard.get('confirmed') is not True or not guard.get('source') or guard.get('condition') is None:
        raise ValueError('行动规则、政策来源及本地审核必须齐备')
    validate_condition(guard['condition'])
    validate_condition(j['trigger'].get('condition'))
    j['trigger'] = {k: j['trigger'].get(k) for k in ('event', 'condition')}
    j['success'] = {k: j['success'].get(k) for k in ('description', 'event', 'evidence')}
    j['guard'] = {k: guard[k] for k in ('condition', 'source', 'confirmed')}
    if type(j.get('timeout_hours')) not in (int, float) or j['timeout_hours'] <= 0:
        raise ValueError('等待时限必须大于 0')
    refs = j.get('block_ids')
    if not isinstance(refs, list) or not refs or any(not isinstance(x, str) for x in refs) or len(refs) != len(set(refs)):
        raise ValueError('Block 引用无效')
    attached = []
    for bid in refs:
        matches = [b for b in blocks if isinstance(b, dict) and b.get('id') == bid]
        if len(matches) != 1:
            raise ValueError('Block 引用缺失或重复：' + bid)
        b = copy.deepcopy(matches[0])
        if not re.fullmatch(r'[A-Za-z][A-Za-z0-9_]*', bid) or b.get('type') not in BLOCK_TYPES:
            raise ValueError('Block ID 或类型无效')
        required(b.get('title'), 'Block 标题')
        required(b.get('content'), 'Block 内容')
        if type(b.get('enabled')) is not bool:
            raise ValueError('Block enabled 必须为布尔值')
        validate_condition(b.get('condition'))
        attached.append(b)
    if not any(b['type'] == 'journey' and b.get('definition_ref') == {'id': j['id'], 'version': j['version']} for b in attached):
        raise ValueError('缺少绑定当前版本的 Journey Block')
    cases = j.pop('cases', [])
    if not isinstance(cases, list):
        raise ValueError('用例必须为数组')
    # Copy only the declared design vocabulary; runtime facts/cases never enter the package.
    keys = ('id', 'version', 'name', 'domain', 'goal', 'subject_type', 'owner_role', 'participant_roles',
            'trigger', 'success', 'failure', 'cancellation', 'unknown_policy', 'timeout_hours',
            'retry_limit', 'sources', 'block_ids', 'guard', 'relations')
    return {k: j[k] for k in keys if k in j}, attached, cases


def outcome(j, facts, event_type, evidence):
    allowed = predicate(j['guard']['condition'], facts)
    if allowed is None:
        return 'waiting_evidence', '行动条件需要的事实未知'
    if allowed is False:
        return 'blocked', '不满足行动条件'
    if event_type == j['success']['event']:
        missing = sorted(set(j['success']['evidence']) - set(evidence))
        if not missing:
            return 'succeeded', '本地测试完成事件与证据齐备'
        return 'ready', '完成证据尚缺：' + ', '.join(missing)
    return 'ready', '条件满足，等待完成事件及证据；未执行外部动作'


def compile_engine(workspace, journey_id):
    j, blocks, cases = prepare(workspace, journey_id)
    tbox = TBox()
    tbox.register_class('Journey', attributes=('journey_type', 'subject_id', 'subject_type', 'goal'))
    template = JourneyTemplate(j['id'], (StageDefinition('lifecycle', '目标运行周期', 0, tuple(
        StepDefinition(s, s, 'lifecycle', index, next_steps=() if s in TERMINAL else tuple(x for x in STATES if x != 'waiting_start' or s == 'waiting_start'))
        for index, s in enumerate(STATES)
    )),))
    compiled_blocks = tuple(ContextBlock(
        block_id=b['id'], context_type=b['type'], content={'title': b['title'], 'text': b['content']},
        condition=Condition(path='studio_matches.' + b['id'], equals=True),
        provenance={'source': b.get('source') or j['sources'], 'basis': b.get('basis', 'design')},
        version=j['version'], status='active' if b['enabled'] else 'disabled',
        metadata={'studio_condition': b.get('condition'), 'enabled': b['enabled']},
    ) for b in blocks)
    pack = IndustryPack('studio-' + digest(j['id'])[:16], j['name'], tbox, (), Glossary(), SourceMappings(),
                        journey_templates=(template,), context_blocks=compiled_blocks, revision=j['version'],
                        runtime_binding={'kind': PROFILE, 'definition': j, 'execution_scope': 'local_fixture'})
    factory = CognitiveFactory()
    build = factory.build(pack)
    contract = factory.test(build, suite='contract')
    results = []
    for case in cases:
        if (not isinstance(case, dict) or not isinstance(case.get('context'), dict) or
                not isinstance(case.get('event'), str) or not isinstance(case.get('evidence'), list) or
                any(not isinstance(x, str) for x in case['evidence']) or
                case.get('expected') not in {'waiting_policy', 'waiting_evidence', 'blocked', 'ready', 'succeeded'}):
            raise ValueError('用例字段结构无效')
        actual, reason = outcome(j, case['context'], case['event'], case['evidence'])
        results.append({'name': case.get('name', ''), 'expected': case['expected'], 'actual': actual,
                        'passed': actual == case['expected'], 'reason': reason})
    return {'engine_id': 'ce_' + build.digest, 'profile': PROFILE, 'scope': 'local_fixture',
            'artifact': build.artifact.to_dict(), 'contract': contract.to_dict(), 'case_results': results,
            'runnable': contract.passed and bool(results) and all(r['passed'] for r in results),
            'harness_connected': False, 'external_actions_enabled': False, 'built_at': now(),
            'limitations': ['单个独立目标生命周期；尚不支持自定义状态图和子 Journey 调度',
                            '事件、事实和证据为本地测试输入，不是真实系统认证回执',
                            '超时在下一次输入时检查；无后台唤醒、外部动作或自动重试']}


class StudioStore:
    def __init__(self, path: str | Path):
        self.path = str(path)
        with self.connect() as db:
            db.executescript('''
                CREATE TABLE IF NOT EXISTS engines(id TEXT PRIMARY KEY, data TEXT NOT NULL);
                CREATE TABLE IF NOT EXISTS instances(id TEXT PRIMARY KEY, engine_id TEXT NOT NULL,
                    subject_id TEXT NOT NULL, run_key TEXT NOT NULL, data TEXT NOT NULL,
                    UNIQUE(engine_id, subject_id, run_key));
                CREATE TABLE IF NOT EXISTS events(instance_id TEXT NOT NULL, event_id TEXT NOT NULL,
                    payload TEXT NOT NULL, result TEXT NOT NULL, sequence INTEGER NOT NULL,
                    PRIMARY KEY(instance_id, event_id));
            ''')

    @contextmanager
    def connect(self):
        db = sqlite3.connect(self.path, timeout=10)
        try:
            with db:
                yield db
        finally:
            db.close()

    def build(self, workspace, journey_id):
        result = compile_engine(workspace, journey_id)
        with self.connect() as db:
            db.execute('INSERT OR REPLACE INTO engines VALUES(?,?)', (result['engine_id'], encoded(result)))
        return result

    def engine(self, engine_id):
        with self.connect() as db:
            row = db.execute('SELECT data FROM engines WHERE id=?', (engine_id,)).fetchone()
        if row is None:
            raise ValueError('引擎不存在，请重新构建')
        result = json.loads(row[0])
        artifact = InferenceMachineArtifact.from_dict(result['artifact'])
        if artifact.computed_digest != artifact.digest or result['engine_id'] != 'ce_' + artifact.digest:
            raise ValueError('引擎制品摘要校验失败')
        return result

    def start(self, engine_id, subject_id, run_key):
        engine = self.engine(engine_id)
        if not engine['runnable']:
            raise ValueError('需定义契约通过，且至少一个自定义条件用例全部通过')
        required(subject_id, '业务对象 ID')
        required(run_key, '运行键')
        instance = {'id': 'run_' + uuid4().hex, 'engine_id': engine_id, 'subject_id': subject_id,
                    'run_key': run_key, 'state': 'waiting_start', 'started': False, 'created_at': now(),
                    'activated_at': None, 'scope': 'local_fixture', 'sequence': 0}
        with self.connect() as db:
            db.execute('INSERT OR IGNORE INTO instances VALUES(?,?,?,?,?)',
                       (instance['id'], engine_id, subject_id, run_key, encoded(instance)))
            row = db.execute('SELECT data FROM instances WHERE engine_id=? AND subject_id=? AND run_key=?',
                             (engine_id, subject_id, run_key)).fetchone()
        return json.loads(row[0])

    def instance(self, instance_id):
        with self.connect() as db:
            row = db.execute('SELECT data FROM instances WHERE id=?', (instance_id,)).fetchone()
            events = db.execute('SELECT result FROM events WHERE instance_id=? ORDER BY sequence', (instance_id,)).fetchall()
        if row is None:
            raise ValueError('实例不存在')
        return {'instance': json.loads(row[0]), 'events': [json.loads(row[0]) for row in events]}

    def apply(self, instance_id, event):
        if not isinstance(event, dict):
            raise ValueError('事件必须为对象')
        for key in ('id', 'type', 'subject_id', 'source'):
            required(event.get(key), 'event.' + key)
        if not isinstance(event.get('facts'), dict) or not isinstance(event.get('evidence'), list):
            raise ValueError('facts 必须为对象，evidence 必须为数组')
        if any(not isinstance(x, str) or not x.strip() for x in event['evidence']):
            raise ValueError('证据标识必须为非空字符串')
        if event['type'].startswith('engine.') and event['type'] not in {'engine.context_updated', 'engine.failed', 'engine.cancelled'}:
            raise ValueError('不支持的运行控制事件')
        payload = encoded(event)
        with self.connect() as db:
            db.execute('BEGIN IMMEDIATE')
            row = db.execute('SELECT data FROM instances WHERE id=?', (instance_id,)).fetchone()
            if row is None:
                raise ValueError('实例不存在')
            inst = json.loads(row[0])
            previous = db.execute('SELECT payload,result FROM events WHERE instance_id=? AND event_id=?', (instance_id, event['id'])).fetchone()
            if previous:
                if previous[0] != payload:
                    raise ValueError('同一事件 ID 的内容发生冲突，未改变实例')
                return {**json.loads(previous[1]), 'duplicate': True}
            if event['subject_id'] != inst['subject_id']:
                raise ValueError('事件对象与实例对象不一致')
            if inst['state'] in TERMINAL:
                raise ValueError('实例已结束，不能继续推进')
            engine = self.engine(inst['engine_id'])
            artifact = InferenceMachineArtifact.from_dict(engine['artifact'])
            j = artifact.package['runtime_binding']['definition']
            before = inst['state']
            received_at = now()
            if event['type'] in {'engine.failed', 'engine.cancelled'}:
                state = 'failed' if event['type'] == 'engine.failed' else 'cancelled'
                reason = j['failure'] if state == 'failed' else j['cancellation']
            elif inst['activated_at'] and (datetime.fromisoformat(received_at) - datetime.fromisoformat(inst['activated_at'])).total_seconds() > j['timeout_hours'] * 3600:
                state, reason = 'failed', '等待超时：' + j['failure']
            elif not inst['started']:
                if event['type'] != j['trigger']['event']:
                    state, reason = 'waiting_start', '等待定义的启动事件：' + j['trigger']['event']
                else:
                    eligible = predicate(j['trigger'].get('condition'), event['facts'])
                    if eligible is not True:
                        state, reason = 'waiting_start', '启动条件未知，需补证' if eligible is None else '不满足启动条件'
                    else:
                        inst['started'], inst['activated_at'] = True, received_at
                        state, reason = outcome(j, event['facts'], event['type'], event['evidence'])
            else:
                state, reason = outcome(j, event['facts'], event['type'], event['evidence'])
            runtime = CognitiveFactory().load_runtime(artifact)
            runtime.ingest({'source_kind': 'manual_card', 'source_id': 'studio:' + inst['id'], 'observed_at': received_at,
                            'entity_id': inst['id'], 'entity_type': 'Journey',
                            'attributes': {'journey_type': j['id'], 'subject_id': inst['subject_id'], 'subject_type': j['subject_type'], 'goal': j['goal']}})
            machine = runtime.reasoning.journey.machine
            machine.restore({'current_steps': {inst['id']: before}, 'history': {}})
            transition = machine.apply(inst['id'], event['id'], state)
            if not transition.accepted:
                raise ValueError('状态机拒绝迁移：' + transition.reason)
            matches, block_decisions = {}, []
            for b in runtime.pack.context_blocks:
                match = predicate(b.metadata.get('studio_condition'), event['facts'])
                matches[b.block_id] = match is True and b.metadata['enabled']
                block_decisions.append({'id': b.block_id, 'eligible': matches[b.block_id], 'condition': match,
                                        'reason': 'disabled' if not b.metadata['enabled'] else 'unknown' if match is None else 'matched' if match else 'mismatch'})
            analysis = runtime.analyze(inst['id'], runtime={'authenticated': False, 'studio_matches': matches},
                                       observation=event['facts'], include_trace=True, token_budget=4096)
            inst.update(state=state, sequence=inst['sequence'] + 1)
            result = {'instance': inst, 'event': event, 'received_at': received_at, 'from_state': before,
                      'to_state': state, 'reason': reason, 'duplicate': False, 'artifact_digest': artifact.digest,
                      'context': analysis['context'], 'context_trace': analysis['context_trace'],
                      'context_selection': analysis['context_selection'], 'block_decisions': block_decisions,
                      'external_actions': [], 'evidence_mode': 'local_fixture'}
            db.execute('INSERT INTO events VALUES(?,?,?,?,?)', (instance_id, event['id'], payload, encoded(result), inst['sequence']))
            db.execute('UPDATE instances SET data=? WHERE id=?', (encoded(inst), instance_id))
        return result
