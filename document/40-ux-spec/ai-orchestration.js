(() => {
  const tabs = [['agents','Agents'],['harness','Harness'],['tests','测试与评估']];
  const escape = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  function mount(host, config = {}) {
    const scope = config.scope || 'project', workspace = config.workspace || '';
    const key = 'cognitive-orchestration-draft-v1:' + JSON.stringify([scope,workspace]);
    const defaults = {name:'',goal:'',instructions:'',model:'',tools:'',harnessRef:'',maxSteps:12,timeout:120};
    let data = {...defaults}, saved = '', dirty = false, result = null;
    let tab = tabs.some(([id]) => id === config.tab) ? config.tab : 'agents';
    const readOnly = !!config.readOnly;
    try {
      const stored = JSON.parse(localStorage.getItem(key) || 'null');
      if(stored?.schema === 1 && stored.data && typeof stored.data === 'object') {
        for(const name of Object.keys(defaults)) if(typeof stored.data[name] === typeof defaults[name]) data[name] = stored.data[name];
        saved = typeof stored.saved === 'string' ? stored.saved : '';
      }
    } catch { /* An unreadable local draft does not become a published configuration. */ }
    const link = name => escape(config.links?.[name] || '#');
    function field(name,label,type='text',placeholder='') {
      return `<label class="ao-field"><span>${label}</span><input name="${name}" type="${type}" value="${escape(data[name])}" placeholder="${escape(placeholder)}" ${type==='number'?'min="1" max="'+(name==='maxSteps'?100:3600)+'" required':''}></label>`;
    }
    function issues() {
      return [
        [!!data.name.trim() && !!data.goal.trim(), 'Agent 名称与目标已填写'],
        [!!data.model.trim(), '模型配置引用已填写'],
        [/^.+@[^@\s]+$/.test(data.harnessRef.trim()), 'Harness 已指定固定版本引用'],
        [data.tools.trim().length > 0 && data.tools.split('\n').filter(x=>x.trim()).every(x=>/^(function|logic|action):\/\/[^\s@]+@[^\s@]+$/.test(x.trim())), '工具引用包含类型与固定版本'],
        [Number.isInteger(data.maxSteps) && data.maxSteps >= 1 && data.maxSteps <= 100 && Number.isInteger(data.timeout) && data.timeout >= 1 && data.timeout <= 3600, '步骤与时间预算在允许范围内']
      ];
    }
    function render() {
      host.classList.add('ao-workbench');
      host.innerHTML = `<header class="ao-heading"><div><small>构建资产 / AI 编排</small><h1>AI 编排</h1><p>定义 Agent 的目标，由 Harness 组织执行，并引用已版本化的本体能力。</p></div><div class="ao-save"><span class="ao-scope">${escape({project:'项目空间',domain:'领域空间',enterprise:'企业空间'}[scope] || scope)}</span>${readOnly?'<button type="button" data-change>提出变更</button>':'<button type="button" class="primary" data-save>保存本地草稿</button>'}</div></header>
        <div class="ao-tabs" role="tablist" aria-label="AI 编排配置">${tabs.map(([id,label])=>`<button type="button" role="tab" id="ao-tab-${id}" aria-controls="ao-panel" aria-selected="${tab===id}" tabindex="${tab===id?0:-1}" data-tab="${id}">${label}</button>`).join('')}</div>
        <div class="ao-layout"><section class="ao-editor" id="ao-panel" role="tabpanel" aria-labelledby="ao-tab-${tab}">
        ${tab==='agents'?`<div class="ao-panel-heading"><h2>Agent 定义</h2><span class="ao-tag">本地草稿</span></div><form><fieldset ${readOnly?'disabled':''}><div class="ao-fields">${field('name','Agent 名称','text','例如：督办协同助手')}${field('model','模型配置引用','text','选择环境中已有的模型配置')}</div><label class="ao-field"><span>目标</span><textarea name="goal" rows="3" placeholder="描述要完成的业务目标与完成标准">${escape(data.goal)}</textarea></label><label class="ao-field"><span>工具引用 <small>每行一个固定版本</small></span><textarea class="ao-code" name="tools" rows="4" placeholder="function://calculate_overdue_days@1.0.0">${escape(data.tools)}</textarea></label><div class="ao-inline-links"><span>从本体能力目录寻找工具</span><a href="${link('logic')}">Logic ↗</a><a href="${link('functions')}">Functions ↗</a><a href="${link('actions')}">Action Types ↗</a></div><details class="ao-advanced"><summary>补充指令</summary><label class="ao-field"><span>指令与边界</span><textarea name="instructions" rows="3" placeholder="补充业务约束、输出格式与交接要求">${escape(data.instructions)}</textarea></label></details></fieldset></form>`:''}
        ${tab==='harness'?`<div class="ao-panel-heading"><h2>Harness 执行配置</h2><span class="ao-tag">本地草稿</span></div><form><fieldset ${readOnly?'disabled':''}>${field('harnessRef','Harness 版本引用','text','例如：supervision-harness@1.0.0')}<div class="ao-fields">${field('maxSteps','最多执行步骤','number')}${field('timeout','时间预算 / 秒','number')}</div><h3>执行边界</h3><div class="ao-policy"><span>Action 调用</span><strong>人工确认后执行</strong></div><div class="ao-policy"><span>工具执行失败</span><strong>暂停并交接人工</strong></div><div class="ao-policy"><span>达到步骤或时间上限</span><strong>终止本次执行</strong></div><p class="ao-note">本页保存执行约束草稿。连接 Harness 后，由运行时校验并实施这些约束。</p></fieldset></form>`:''}
        ${tab==='tests'?`<div class="ao-panel-heading"><h2>测试与评估</h2><button type="button" data-check>检查当前配置</button></div><p class="ao-note">先检查名称、目标、版本引用与执行预算，再连接 Harness 进行场景试跑。</p><div class="ao-checks" aria-live="polite">${result?result.map(([ok,label])=>`<div><span class="${ok?'ao-ok':'ao-pending'}">${ok?'✓':'—'}</span><span>${label}</span><small>${ok?'格式符合':'待补充'}</small></div>`).join(''):'<div class="ao-empty">尚未检查配置</div>'}</div><div class="ao-runtime"><div><h3>Harness 运行</h3><p>尚未连接运行时，暂无试跑记录或查询轨迹。</p></div><span class="ao-tag">未连接</span></div><p class="ao-note">配置检查仅验证本地格式；引用是否存在、访问权限与运行效果由服务端验证。</p>`:''}
        </section><aside class="ao-context" aria-label="能力组合说明"><h2>执行关系</h2><ol><li><small>01 · 目标</small><strong data-summary-name>${escape(data.name || 'Agent')}</strong><span>理解目标与选择工具</span></li><li><small>02 · 执行核心</small><strong>Harness</strong><span>管理上下文、预算与人工介入</span></li><li><small>03 · 本体能力</small><strong>Logic · Functions · Action Types</strong><span>判定、查询计算与受控变更</span></li></ol><div class="ao-context-foot"><span class="ao-tag">运行时未连接</span><p>保存位置：当前浏览器草稿</p></div></aside></div><footer class="ao-status" role="status">${saved?'已保存本地草稿':'尚未保存'} · ${readOnly?'只读':'未发布'}</footer>`;
    }
    function capture(event) {
      const input = event.target;
      if(!readOnly && Object.hasOwn(defaults,input.name)) {
        data[input.name] = input.type==='number' ? Number(input.value) : input.value;
        dirty = true; result = null;
        host.querySelector('.ao-status').textContent = '有未保存的修改 · 当前浏览器草稿';
        if(input.name==='name') host.querySelector('[data-summary-name]').textContent = input.value || 'Agent';
      }
    }
    function click(event) {
      const button = event.target.closest('button');
      if(!button || !host.contains(button)) return;
      if(button.dataset.tab) {tab = button.dataset.tab; render(); config.onTab?.(tab); host.querySelector(`[data-tab="${tab}"]`).focus();}
      if(button.hasAttribute('data-change')) config.onRequestChange?.();
      if(button.hasAttribute('data-check')) {result = issues(); render(); host.querySelector('[data-check]').focus();}
      if(button.hasAttribute('data-save') && !readOnly) {
        try {
          saved = new Date().toISOString();
          localStorage.setItem(key,JSON.stringify({schema:1,data,saved}));
          dirty = false;
          host.querySelector('.ao-status').textContent = '已保存本地草稿 · 未发布';
        } catch {host.querySelector('.ao-status').textContent = '保存失败：浏览器存储不可用，请保留当前页面。';}
      }
    }
    function keydown(event) {
      if(event.target.getAttribute('role')!=='tab') return;
      const current = tabs.findIndex(([id])=>id===tab);
      const next = {ArrowRight:(current+1)%3,ArrowLeft:(current+2)%3,Home:0,End:2}[event.key];
      if(next===undefined) return;
      event.preventDefault(); host.querySelector(`[data-tab="${tabs[next][0]}"]`).click();
    }
    const preventSubmit = event => event.preventDefault();
    render(); host.addEventListener('input',capture); host.addEventListener('click',click); host.addEventListener('keydown',keydown); host.addEventListener('submit',preventSubmit);
    return {isDirty:()=>dirty,setTab(value){if(value!==tab && tabs.some(([id])=>id===value)){tab=value;render();}},destroy(){host.removeEventListener('input',capture);host.removeEventListener('click',click);host.removeEventListener('keydown',keydown);host.removeEventListener('submit',preventSubmit);host.replaceChildren();}};
  }
  window.CognitiveAiOrchestration = {mount};
  function boot() {
    const host = document.querySelector('[data-ai-orchestration]'); if(!host) return;
    const context = window.CognitiveWorkspace, query = new URLSearchParams(location.search);
    const app = mount(host,{scope:context?.scope,workspace:query.get('workspace_id') || '',readOnly:context?.readOnly,tab:query.get('tab'),
      links:Object.fromEntries([['logic','business-map-logic.html'],['functions','functions.html'],['actions','business-map-action.html']].map(([name,href])=>[name,context?.url(href,{demo:true}) || href])),
      onTab(tab){const url=new URL(location.href);url.searchParams.set('tab',tab);history.replaceState(null,'',url);},
      onRequestChange(){location.href=context.url(location.href,{change:true});}});
    window.addEventListener('beforeunload',event=>{if(app.isDirty()){event.preventDefault();event.returnValue='';}});
  }
  if(document.readyState==='loading') document.addEventListener('DOMContentLoaded',boot); else boot();
})();
