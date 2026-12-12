(function(){
  const body=document.body;
  if(!body||!body.classList.contains('ux-context-pending'))return;
  const query=new URLSearchParams(location.search);
  const required=(body.dataset.uxRequired||'').split(',').map(item=>item.trim()).filter(Boolean);
  const fixtureKey=body.dataset.uxFixture||'';
  const fixture=query.get('fixture');
  const label=body.dataset.uxLabel||'Repository Projection';
  const directCopy=body.dataset.uxDirectCopy||'该页面必须由上游 Repository 上下文进入。直接打开时不会预装业务数据。';
  const fixtureCopy=body.dataset.uxFixtureCopy||'当前内容为合成交互样例，不代表 Repository 数据；页面动作不产生外部副作用。';
  const returnHref=body.dataset.uxReturnHref||'index.html';
  const returnLabel=body.dataset.uxReturnLabel||'返回工作台';
  const values=Object.fromEntries(required.map(key=>[key,query.get(key)]));

  if(fixture&&fixture===fixtureKey){
    body.classList.remove('ux-context-pending');
    document.getElementById?.('dintal-cognitive-nav')?.style.removeProperty('display');
    const banner=document.createElement('div');
    banner.className='ux-fixture-banner';
    const strong=document.createElement('b');strong.textContent='UX FIXTURE';
    const copy=document.createElement('span');copy.textContent=fixtureCopy;
    const code=document.createElement('code');code.textContent=`fixture://${fixtureKey}`;
    banner.append(strong,copy,code);
    const host=document.querySelector('.main, main, .shell, .main-wrap, .page, .app');
    if(host)host.insertBefore(banner,host.firstChild);else body.prepend(banner);
    if(!document.title.startsWith('[UX 样例]'))document.title=`[UX 样例] ${document.title}`;
    return;
  }

  body.classList.remove('ux-context-pending');
  body.classList.add('ux-interactive-prototype');
  document.getElementById?.('dintal-cognitive-nav')?.style.removeProperty('display');
})();
