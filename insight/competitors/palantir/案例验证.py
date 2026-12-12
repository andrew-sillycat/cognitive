"""研究用候选规则。纯内存、合成数据，未连接租户或外部业务服务。"""
from dataclasses import dataclass, replace
from collections import defaultdict
import unittest


@dataclass(frozen=True)
class Definition:
    ref: str
    rev: int
    label: str
    requires: tuple = ()


def bind(root, catalog):
    pinned = {}
    visiting = set()
    def visit(ref):
        if ref in visiting:
            raise ValueError("循环引用")
        if ref in pinned:
            return
        visiting.add(ref)
        item = catalog[ref]
        for child in item.requires:
            visit(child)
        pinned[ref] = item
        visiting.remove(ref)
    visit(root)
    return pinned


def effective(source, edit, strategy):
    if strategy not in ('manual', 'recent'):
        raise ValueError(strategy)
    if strategy == 'recent' and source[0] == edit[0]:
        raise ValueError('需明确同一时间戳的业务规则')
    return edit[1] if strategy == 'manual' or edit[0] > source[0] else source[1]


class External:
    """模拟提供请求去重和按请求号查询的外部服务。"""
    def __init__(self):
        self.receipts = {}

    def execute(self, request, payload, *, permitted, version, expected,
                preview=False, lose_reply=False):
        if not permitted:
            raise PermissionError()
        if preview:
            return '预览'
        if request in self.receipts:
            old, receipt = self.receipts[request]
            if old != payload:
                raise ValueError('同一个请求号对应两个意图')
            return receipt
        if version != expected:
            raise ValueError('版本过时')
        receipt = 'R' + str(len(self.receipts)+1)
        self.receipts[request] = (payload, receipt)
        if lose_reply:
            raise TimeoutError()
        return receipt


def affected(events, legs):
    result = defaultdict(set)
    for event in set(events):
        order, leg = legs[event]
        result[order].add(leg)
    return dict(result)


def shortage(stock, inbound, demand):
    if len({unit for _,unit in (stock,inbound,demand)}) != 1:
        raise ValueError("单位不一致")
    return max(0, demand[0]-stock[0]-inbound[0])


def dispatch(samples, calendars):
    # 样本为 (发生分钟, 摄氏度)，同一时间只允许一个确定值
    readings = {}
    for t,v in samples:
        if t in readings and readings[t] != v:
            raise ValueError('同一时间存在冲突观测')
        readings[t]=v
    last = sorted(readings)[-2:]
    if len(last)<2 or last[1]-last[0]!=5 or min(readings[t] for t in last)<80:
        return None
    return next((slot for slot in sorted(calendars)
                 if {'设备','技师'} <= calendars[slot]), '待调度')


class DesignTests(unittest.TestCase):
    def test_versions(self):
        c = {'view':Definition('view',1,'订单视图',('order',))}
        with self.assertRaises(KeyError):
            bind('view',c)
        c['order']=Definition('order',1,'订单')
        old=bind('view',c)
        c['order']=replace(c['order'],rev=2,label='预订')
        self.assertEqual(old['order'].label,'订单')
        self.assertEqual(bind('view',c)['order'].label,'预订')
        c['order']=replace(c['order'],requires=('view',))
        with self.assertRaises(ValueError):
            bind('view',c)

    def test_edits(self):
        for policy,expected in [('manual','高'),('recent','中')]:
            self.assertEqual(effective((920,'中'),(910,'高'),policy),expected)

    def test_flights(self):
        self.assertEqual(affected(['c1','c1','c2'],{'c1':('b1','s1'),'c2':('b1','s2')}),
                         {'b1':{'s1','s2'}})
        svc=External()
        args=dict(request='q1',payload=('b1','f7'),version=4,expected=4,permitted=True)
        self.assertEqual(svc.execute(**args,preview=True),'预览')
        self.assertFalse(svc.receipts)
        with self.assertRaises(TimeoutError):
            svc.execute(**args,lose_reply=True)
        self.assertEqual(svc.receipts['q1'][1],svc.execute(**args))
        self.assertEqual(len(svc.receipts),1)
        with self.assertRaises(ValueError):
            svc.execute(**dict(args,payload=('b1','f8')))
        with self.assertRaises(PermissionError):
            svc.execute(**dict(args,permitted=False))

    def test_procurement(self):
        self.assertEqual(shortage((38,'件'),(12,'件'),(80,'件')),30)
        with self.assertRaises(ValueError):
            shortage((38,'件'),(12,'箱'),(80,'件'))
        svc=External()
        with self.assertRaises(ValueError):
            svc.execute('p1',('sku1',30),permitted=True,version=2,expected=1)
        self.assertFalse(svc.receipts)
        self.assertEqual(shortage((50,'件'),(12,'件'),(80,'件')),18)

    def test_machine(self):
        c={10:{'技师'},11:{'技师','设备'}}
        self.assertEqual(dispatch([(5,84),(0,81),(5,84)],c),11)
        self.assertIsNone(dispatch([(5,84),(5,84)],c))
        self.assertIsNone(dispatch([(0,81),(10,84)],c))
        self.assertEqual(dispatch([(0,81),(5,84)],{}),'待调度')
        with self.assertRaises(ValueError):
            dispatch([(5,90),(5,85)],c)


if __name__=='__main__':
    unittest.main(verbosity=2)
