const escape=v=>v.replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const inline=v=>escape(v).replace(/\*\*(.+?)\*\*/g,'<strong>$1</strong>').replace(/`([^`]+)`/g,'<code>$1</code>');

// Render the headings, paragraphs, lists and tables used by our local contract.
// Raw HTML and links are intentionally treated as text.
export function renderContract(markdown){
 const sections=markdown.split(/^## /m),intro=sections.shift();
 function body(source){return source.trim().split(/\n\s*\n/).map(block=>{
  if(block.startsWith('|')){const rows=block.split('\n').filter(line=>!/^\|[\s:|\-]+\|$/.test(line)).map(line=>line.split('|').slice(1,-1).map(c=>c.trim()));
   return '<div class="metadata-table" tabindex="0" role="region" aria-label="元数据字段表，可横向滚动"><table><thead><tr>'+rows[0].map(c=>'<th scope="col">'+inline(c)+'</th>').join('')+'</tr></thead><tbody>'+rows.slice(1).map(row=>'<tr>'+row.map(c=>'<td>'+inline(c)+'</td>').join('')+'</tr>').join('')+'</tbody></table></div>';
  }
  if(block.startsWith('- '))return '<ul>'+block.split('\n').map(line=>'<li>'+inline(line.replace(/^- /,''))+'</li>').join('')+'</ul>';
  if(block.startsWith('### '))return '<h3>'+inline(block.slice(4))+'</h3>';
  if(block.startsWith('# '))return '';
  return '<p>'+inline(block).replaceAll('\n','<br>')+'</p>';
 }).join('');}
 return '<div class="metadata-intro">'+body(intro)+'</div>'+sections.map((s,i)=>{const end=s.indexOf('\n'),title=s.slice(0,end);return `<details class="metadata-section" ${i===1?'open':''}><summary>${inline(title)}</summary><div class="metadata-section-body">${body(s.slice(end+1))}</div></details>`;}).join('');
}

export function mountMetadata(){
 document.querySelector('.topbar-actions').insertAdjacentHTML('afterbegin','<button id="metadataOpen" aria-haspopup="dialog">Journey 元数据</button>');
 document.body.insertAdjacentHTML('beforeend',`<dialog id="metadataDialog" aria-labelledby="metadataTitle"><form method="dialog" class="metadata-heading"><div><div class="eyebrow">JOURNEY / DEFINITION CONTRACT</div><h2 id="metadataTitle">Journey 元数据</h2></div><button aria-label="关闭 Journey 元数据">×</button></form><div class="metadata-toolbar"><span>字段定义 · 类型与约束 · 审查要求</span><a href="../journey-metadata.md" download="journey-metadata.md">下载定义文档 ↗</a></div><div id="metadataContent" aria-live="polite"></div></dialog>`);
 const dialog=document.getElementById('metadataDialog'),content=document.getElementById('metadataContent');
 let loaded=false;
 async function show(){if(!dialog.open)dialog.showModal();if(loaded)return;content.textContent='正在加载元数据定义…';try{const response=await fetch('../journey-metadata.md');if(!response.ok)throw Error('HTTP '+response.status);content.innerHTML=renderContract(await response.text());loaded=true;}catch{content.innerHTML='<p>元数据定义暂时无法加载。请检查本地服务后重试。</p><button id="metadataRetry">重新加载</button>';document.getElementById('metadataRetry').onclick=show;}}
 document.getElementById('metadataOpen').onclick=show;
 window.addEventListener('hashchange',()=>{if(location.hash==='#metadata')show();});
 if(location.hash==='#metadata')show();
}
