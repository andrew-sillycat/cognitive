import fs from 'node:fs';
import {ChromeVisualBrowser,findChrome} from '/Users/andredw/.codex/skills/archify/bin/visual-check.mjs';
const dir='/Users/andredw/workspace/cognitive/artifacts/five-layer-architecture';
const browser=new ChromeVisualBrowser(findChrome());
try {
await browser.inspect({artifactPath:dir+'/architecture.html',width:1920,height:1080,theme:'light'});
const session=await browser.sessionPromise;
const evaluate=async expression => {
 const r=await browser.cdp.send('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true},session,30000);
 if(r.exceptionDetails)throw Error(JSON.stringify(r.exceptionDetails));
 return r.result.value;
};
for(const format of ['png','svg']) {
 const data=await evaluate(`new Promise((resolve,reject)=>{
 const original=URL.createObjectURL;
 HTMLAnchorElement.prototype.click=function(){};
 URL.createObjectURL=function(blob){
  const url=original.call(URL,blob);
  if(blob.type.includes('${format}')) {const reader=new FileReader();reader.onload=()=>resolve(reader.result);reader.readAsDataURL(blob);URL.createObjectURL=original;}
  return url;
 };
 document.querySelector('button[data-format="${format}"]').click();
 setTimeout(()=>reject(new Error(document.documentElement.getAttribute('data-last-export-error')||'Export timeout')),20000);
})`);
 fs.writeFileSync(dir+'/architecture.'+format,Buffer.from(data.split(',')[1],'base64'));
 console.log(format,fs.statSync(dir+'/architecture.'+format).size);
}
}finally{await browser.close();}
