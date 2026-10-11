(function(){
  function toast(message){
    let region=document.querySelector('.dr-toast-region');
    if(!region){region=document.createElement('div');region.className='dr-toast-region';document.body.append(region)}
    const item=document.createElement('div');item.className='dr-toast';item.textContent=String(message||'操作已记录');region.append(item);
    setTimeout(()=>item.remove(),2600);
  }
  function selectInGroup(element,selector){
    const scope=element.closest('[data-select-scope]')||document;
    scope.querySelectorAll(selector).forEach(item=>item.classList.remove('active'));
    element.classList.add('active');
  }
  function openDrawer(title,html){
    const drawer=document.getElementById('drDrawer');
    const mask=document.getElementById('drDrawerMask');
    if(!drawer)return;
    const heading=drawer.querySelector('[data-drawer-title]');
    const body=drawer.querySelector('[data-drawer-body]');
    if(heading)heading.textContent=title;
    if(body)body.innerHTML=html;
    drawer.querySelectorAll('[data-drawer-context-action]').forEach(action=>action.hidden=true);
    drawer.classList.add('open');drawer.setAttribute('aria-hidden','false');mask?.classList.add('open');
  }
  function closeDrawer(){
    document.getElementById('drDrawer')?.classList.remove('open');
    document.getElementById('drDrawer')?.setAttribute('aria-hidden','true');
    document.getElementById('drDrawerMask')?.classList.remove('open');
  }
  window.drToast=toast;
  window.drSelectInGroup=selectInGroup;
  window.drOpenDrawer=openDrawer;
  window.drCloseDrawer=closeDrawer;
  document.addEventListener('keydown',event=>{if(event.key==='Escape')closeDrawer()});
})();
