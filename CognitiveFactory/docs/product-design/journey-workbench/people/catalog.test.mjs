import {test} from 'node:test';
import assert from 'node:assert/strict';
import {initialPackage,runChecks,validatePackage,project,checkProposal,scenarios} from './catalog.mjs';
test('条件与行动守卫遵守证据边界',()=>{const pkg=initialPackage();assert.deepEqual(validatePackage(pkg),[]);const results=runChecks(pkg);assert.deepEqual(results.filter(r=>!r.passed),[]);});
test('假设不构成业务授权，实例不进入定义',()=>{const pkg=initialPackage();assert.equal(pkg.policy.max_discount_pct,null);assert.equal(pkg.policy.review_status,'pending');assert.equal(Object.hasOwn(pkg,'instance'),false);assert.equal(pkg.context_blocks.find(b=>b.id==='knowledge.roi').basis,'场景推断');});
test('并行复核保留源 Journey，缺失权限不披露记忆',()=>{const pkg=initialPackage();assert.ok(pkg.relations.some(e=>e.from==='negotiation'&&e.to==='discovery'&&e.mode==='并行复核'));assert.equal(project(pkg,{journey:{id:'negotiation'}}).find(b=>b.id==='memory.relationship').visible,false);});
test('折扣输入越界不能通过守卫',()=>{const pkg=initialPackage();pkg.policy={authority_ref:'SIM-POLICY',review_status:'confirmed',max_discount_pct:15};for(const discount_pct of [-1,101])assert.equal(checkProposal(pkg,{...scenarios.cfo,discount_pct}).state,'blocked');});
