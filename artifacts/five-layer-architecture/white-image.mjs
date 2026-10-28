import fs from 'node:fs';
import {ChromeVisualBrowser,findChrome} from '/Users/andredw/.codex/skills/archify/bin/visual-check.mjs';
const dir='/Users/andredw/workspace/cognitive/artifacts/five-layer-architecture';
let svg=fs.readFileSync(dir+'/architecture.svg','utf8');
svg=svg.replace(/<rect[^>]*fill="url\(#grid\)"[^>]*\/>/g,'');
svg=svg.replace('</svg>','<style>:root{--bg:#fff!important;--grid:#fff!important;--text:#0f172a!important;--text-muted:#64748b!important;} .c-grid{display:none}</style></svg>');
svg=svg.replace('viewBox="0 0 1390 670"','viewBox="0 -65 1390 785"').replace('height="670"','height="785"');
svg=svg.replace('</svg>','<text x="360" y="-25" fill="#0f172a" font-family="PingFang SC,sans-serif" font-size="24" font-weight="600">Cognitive 五层工程架构</text><text x="1020" y="-25" fill="#64748b" font-family="PingFang SC,sans-serif" font-size="14">目标设计 · v0.2</text><text x="360" y="685" fill="#475569" font-family="PingFang SC,sans-serif" font-size="13">发布：ChangeSet → 校验 → 评审 → Release　｜　反馈：执行回执 → 本体事实准入</text><text x="360" y="710" fill="#64748b" font-family="PingFang SC,sans-serif" font-size="12">所有层受租户与项目授权约束；设计态不执行生产写入；项目固定依赖版本。</text></svg>');
svg=svg.replaceAll('#f8fafc','#ffffff').replaceAll('rgb(248, 250, 252)','rgb(255, 255, 255)');
fs.writeFileSync(dir+'/architecture-white.svg',svg);
const browser=new ChromeVisualBrowser(findChrome());
try{
const sid=await browser.sessionPromise;
await browser.cdp.send('Emulation.setDeviceMetricsOverride',{width:2780,height:1570,deviceScaleFactor:1,mobile:false},sid);
const html='<!doctype html><meta charset="UTF-8"><style>html,body{margin:0;background:white}svg{width:2780px;height:1570px;display:block}</style>'+svg;
await browser.cdp.send('Page.navigate',{url:'about:blank'},sid);
await browser.cdp.send('Runtime.evaluate',{expression:'document.write('+JSON.stringify(html)+');document.close()'},sid);
await browser.cdp.send('Runtime.evaluate',{expression:'document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))))',awaitPromise:true},sid);
const shot=await browser.cdp.send('Page.captureScreenshot',{format:'png',captureBeyondViewport:true},sid);
fs.writeFileSync(dir+'/architecture-white.png',Buffer.from(shot.data,'base64'));
}finally{await browser.close()}
