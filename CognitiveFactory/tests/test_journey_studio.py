"""Executable Studio→Factory→ContextEngine lifecycle and persistence checks."""
import copy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from context_engine.adapters.journey_studio import StudioStore, compile_engine, predicate, prepare


def workspace(domain='设备服务'):
    j = dict(id='journey_test', version='0.1.0', status='draft', name=domain+'申请', domain=domain,
             goal='处理申请并取得确认', subject_type='Request', owner_role='负责人', participant_roles=[],
             trigger={'event': 'request.opened', 'condition': None},
             success={'description': '确认完成', 'event': 'request.completed', 'evidence': ['receipt']},
             guard={'condition': {'path': 'approval.granted', 'equals': True}, 'source': 'SOP §1', 'confirmed': True},
             failure='移交负责人', cancellation='记录撤回', unknown_policy='等待补证', timeout_hours=24,
             retry_limit=2, sources=['SOP v1'], block_ids=['block_goal', 'block_knowledge'], relations=[],
             cases=[{'id': 'case_success', 'name': '完成', 'context': {'approval': {'granted': True}}, 'event': 'request.completed',
                     'evidence': ['receipt'], 'expected': 'succeeded'}])
    return {'schema': 'journey-studio/0.3', 'journeys': [j], 'snapshots': [], 'blocks': [
        {'id': 'block_goal', 'type': 'journey', 'title': j['name'], 'content': j['goal'], 'condition': None,
         'source': 'SOP v1', 'basis': 'source', 'enabled': True, 'definition_ref': {'id': j['id'], 'version': j['version']}},
        {'id': 'block_knowledge', 'type': 'knowledge', 'title': '已授权说明', 'content': '展示已授权信息',
         'condition': {'not': {'path': 'restricted', 'equals': True}}, 'source': 'SOP v1', 'basis': 'source', 'enabled': True},
    ]}


class StudioTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.path = Path(self.tmp.name) / 'studio.sqlite'
        self.store = StudioStore(self.path)

    def event(self, id, type='engine.context_updated', facts=None, evidence=None, subject='request_1'):
        return {'id': id, 'type': type, 'source': 'test_fixture', 'subject_id': subject,
                'facts': facts or {}, 'evidence': evidence or []}

    def test_build_runs_multiple_domains_and_keeps_inputs_out_of_artifact(self):
        for domain in ['设备服务', '金融开户']:
            result = compile_engine(workspace(domain), 'journey_test')
            self.assertTrue(result['runnable'])
            self.assertFalse(result['harness_connected'])
            self.assertNotIn('cases', result['artifact']['package']['runtime_binding']['definition'])
        invalid = workspace()
        invalid['journeys'][0]['relations'] = [{'target': 'missing'}]
        with self.assertRaisesRegex(ValueError, '协同'):
            compile_engine(invalid, 'journey_test')

    def test_events_context_evidence_idempotency_and_restore(self):
        build = self.store.build(workspace(), 'journey_test')
        instance = self.store.start(build['engine_id'], 'request_1', 'test')
        self.assertEqual(instance, self.store.start(build['engine_id'], 'request_1', 'test'))
        iid = instance['id']
        first = self.store.apply(iid, self.event('early', 'request.completed', {'approval': {'granted': True}}, ['receipt']))
        self.assertEqual(first['to_state'], 'waiting_start')
        started = self.store.apply(iid, self.event('start', 'request.opened'))
        self.assertEqual(started['to_state'], 'waiting_evidence')
        decision = next(b for b in started['block_decisions'] if b['id'] == 'block_knowledge')
        self.assertEqual(decision['reason'], 'unknown')
        self.assertFalse(decision['eligible'])
        denied = self.store.apply(iid, self.event('denied', facts={'approval': {'granted': False}}))
        self.assertEqual(denied['to_state'], 'blocked')
        ready = self.store.apply(iid, self.event('ready', facts={'approval': {'granted': True}, 'restricted': False}))
        self.assertEqual(ready['to_state'], 'ready')
        self.assertIn('block_knowledge', ready['context_selection']['included_block_ids'])
        self.assertEqual(set(ready['context']), {'journey', 'tool', 'rule_policy', 'workflow', 'knowledge', 'memory', 'glossary', 'response'})
        missing = self.store.apply(iid, self.event('missing', 'request.completed', {'approval': {'granted': True}}))
        self.assertEqual(missing['to_state'], 'ready')
        done_event = self.event('done', 'request.completed', {'approval': {'granted': True}}, ['receipt'])
        done = self.store.apply(iid, done_event)
        self.assertEqual(done['to_state'], 'succeeded')
        restored = StudioStore(self.path)
        self.assertTrue(restored.apply(iid, done_event)['duplicate'])
        self.assertEqual(len(restored.instance(iid)['events']), 6)
        with self.assertRaisesRegex(ValueError, '冲突'):
            restored.apply(iid, {**done_event, 'facts': {}})
        with self.assertRaisesRegex(ValueError, '已结束'):
            restored.apply(iid, self.event('later'))

    def test_unknown_negation_types_and_subject_isolation(self):
        self.assertIsNone(predicate({'not': {'path': 'a', 'equals': True}}, {}))
        self.assertIsNone(predicate({'path': 'a', 'equals': None}, {'a': None}))
        self.assertFalse(predicate({'path': 'a', 'equals': True}, {'a': 1}))
        build = self.store.build(workspace(), 'journey_test')
        a = self.store.start(build['engine_id'], 'request_1', 'a')
        b = self.store.start(build['engine_id'], 'request_1', 'b')
        with self.assertRaisesRegex(ValueError, '对象不一致'):
            self.store.apply(a['id'], self.event('x', subject='request_other'))
        self.store.apply(a['id'], self.event('x', 'engine.cancelled'))
        self.assertEqual(self.store.instance(b['id'])['instance']['state'], 'waiting_start')

    def test_failed_cases_and_drift_cannot_start_as_verified(self):
        w = workspace()
        w['journeys'][0]['cases'][0]['expected'] = 'blocked'
        result = self.store.build(w, 'journey_test')
        self.assertFalse(result['runnable'])
        with self.assertRaisesRegex(ValueError, '自定义条件用例'):
            self.store.start(result['engine_id'], 'request_1', 'x')
        good = self.store.build(workspace(), 'journey_test')
        w2 = workspace()
        w2['journeys'][0]['goal'] = '改变目标'
        changed = self.store.build(w2, 'journey_test')
        self.assertNotEqual(good['engine_id'], changed['engine_id'])

    def test_trigger_unknown_timeout_and_tamper_detection(self):
        w = workspace()
        w['journeys'][0]['trigger']['condition'] = {'path': 'eligible', 'equals': True}
        result = self.store.build(w, 'journey_test')
        iid = self.store.start(result['engine_id'], 'request_1', 'clock')['id']
        unknown = self.store.apply(iid, self.event('unknown', 'request.opened'))
        self.assertEqual(unknown['to_state'], 'waiting_start')
        with patch('context_engine.adapters.journey_studio.now', return_value='2026-09-17T00:00:00+00:00'):
            started = self.store.apply(iid, self.event('start', 'request.opened', {'eligible': True}))
        self.assertEqual(started['to_state'], 'waiting_evidence')
        with patch('context_engine.adapters.journey_studio.now', return_value='2026-09-19T00:00:00+00:00'):
            timed = self.store.apply(iid, self.event('timeout'))
        self.assertEqual(timed['to_state'], 'failed')
        self.assertIn('超时', timed['reason'])
        result['artifact']['package']['runtime_binding']['definition']['goal'] = '被篡改'
        with self.store.connect() as db:
            db.execute('UPDATE engines SET data=? WHERE id=?', (json.dumps(result), result['engine_id']))
        with self.assertRaises(ValueError):
            self.store.engine(result['engine_id'])

    def test_malformed_definitions_fail_before_build(self):
        for mutate in [
            lambda j: j.update(guard={'condition': None, 'source': 'SOP', 'confirmed': True}),
            lambda j: j.update(trigger={'event': 'engine.cancelled', 'condition': None}),
            lambda j: j.update(success={'event': 'request.completed', 'description': '完成', 'evidence': []}),
            lambda j: j.update(guard={'condition': {'not': {'path': 'a', 'equals': {'x': 1}}}, 'source': 'SOP', 'confirmed': True}),
        ]:
            w = workspace(); mutate(w['journeys'][0])
            with self.assertRaises(ValueError):
                compile_engine(w, 'journey_test')


if __name__ == '__main__':
    unittest.main()
