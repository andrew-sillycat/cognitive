import re

with open("assembly-canvas.html", "r", encoding="utf-8") as f:
    html = f.read()

# 1. Update CSS
css_additions = """
/* Node Styling (HTML based) */
.html-nodes { position: absolute; inset: 0; pointer-events: none; }
.hn { position: absolute; pointer-events: auto; transform: translate(-50%, -50%); transition: transform 0.15s; }
.hn.dragging { cursor: grabbing !important; }

/* Source Node */
.hn-src { display: flex; align-items: center; gap: 8px; padding: 8px 16px; border-radius: 8px; border: 2px solid #bfdbfe; background: #eff6ff; color: #3b82f6; width: 140px; box-shadow: 0 1px 2px rgba(0,0,0,0.05); }
.hn-src .icon { font-weight: 900; font-family: monospace; border: 1px solid currentColor; padding: 0 4px; border-radius: 4px; }

/* Entity Node */
.hn-ent { display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 6px 16px; border-radius: 9999px; border: 2px solid #6ee7b7; background: #ecfdf5; color: #059669; min-width: 120px; box-shadow: 0 1px 2px rgba(0,0,0,0.05); }
.hn-ent-icon { display: flex; align-items: center; gap: 4px; font-weight: 800; font-size: 13px; }
.hn-ent-meta { font-size: 9px; opacity: 0.8; }
.hn-ent .tooltip { position: absolute; top: -30px; background: #1e293b; color: #fff; padding: 4px 8px; border-radius: 4px; font-size: 10px; opacity: 0; pointer-events: none; white-space: nowrap; transition: opacity 0.2s; }
.hn-ent:hover .tooltip { opacity: 1; }

/* Attribute Node */
.hn-attr { display: flex; align-items: center; gap: 4px; padding: 4px 10px; border-radius: 9999px; border: 1px solid #e2e8f0; background: #fff; color: #64748b; font-family: 'SF Mono', monospace; font-size: 10px; box-shadow: 0 1px 2px rgba(0,0,0,0.05); }
.hn-attr.id-attr { border-color: #fde68a; background: #fffbeb; color: #d97706; }

/* Task Node */
.hn-task { display: flex; align-items: center; gap: 10px; padding: 12px 16px; border-radius: 12px; border: 2px solid transparent; border-left: 4px solid #a855f7; background: #f5f3ff; color: #7e22ce; width: 180px; box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1); }
.hn-task .icon { background: #a855f7; color: white; width: 24px; height: 24px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 12px; }
.hn-task div { display: flex; flex-direction: column; }
.hn-task span.title { font-weight: 800; font-size: 13px; }
.hn-task span.sub { font-size: 10px; opacity: 0.7; }

/* Edge Styling */
path.edge { fill: none; transition: d 0.15s; }
.edge-src-ent { stroke: #94a3b8; stroke-width: 2; stroke-dasharray: 5 5; }
.edge-ent-tsk { stroke: #10b981; stroke-width: 2; }
.edge-sem { stroke: #f59e0b; stroke-width: 2; stroke-dasharray: 4 4; }
.edge-attr { stroke: #e2e8f0; stroke-width: 1.5; }
.topo-group { fill: #f8fafc; stroke: #cbd5e1; stroke-width: 1.5; stroke-dasharray: 4 4; rx: 12px; transition: all 0.3s; }
.sem-label-box { fill: #fff; stroke: #f59e0b; stroke-width: 1; rx: 4px; }
.sem-label-text { fill: #d97706; font-size: 10px; font-weight: 800; text-anchor: middle; dominant-baseline: middle; }

/* Graph mode style overrides */
body.graph-mode .hn-src { display: none !important; }
body.graph-mode .hn-task { display: none !important; }
body.graph-mode .topo-group { display: none !important; }
body.graph-mode .edge-src-ent { display: none !important; }
body.graph-mode .edge-ent-tsk { display: none !important; }
body.graph-mode .sem-label-box, body.graph-mode .sem-label-text { display: none !important; }
body.graph-mode .hn-ent { width: 90px; height: 90px; border-radius: 50%; border-width: 3px; }
body.graph-mode .hn-attr { width: 45px; height: 45px; border-radius: 50%; padding: 0; justify-content: center; word-break: break-all; text-align: center; }
body.graph-mode .hn-attr span.icon { display: none; }
body.graph-mode .hn { cursor: grab; }

body.topo-mode .hn { cursor: default; }

"""
html = html.replace("/* ── 中：图谱画布 SVG ── */", css_additions + "\n/* ── 中：图谱画布 SVG ── */")

# 2. Update Canvas HTML
new_canvas = """    <section class="col canvas">
      <svg class="graph-stage" viewBox="0 0 1000 620" preserveAspectRatio="xMidYMid meet" aria-hidden="true" style="background:#fff">
        <defs>
          <marker id="arrow-gray" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M 0 0 L 10 5 L 0 10 z" fill="#94a3b8" /></marker>
          <marker id="arrow-green" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M 0 0 L 10 5 L 0 10 z" fill="#10b981" /></marker>
        </defs>

        <g class="topo-groups">
          <rect class="topo-group" id="group-oa" x="330" y="100" width="240" height="280"></rect>
          <rect class="topo-group" id="group-up" x="330" y="440" width="240" height="120"></rect>
        </g>

        <!-- 连线层 -->
        <g class="g-edges">
          <!-- Attribute Edges -->
          <path class="edge edge-attr" data-ed="belong 客户 phone" />
          <path class="edge edge-attr" data-ed="belong 客户 cname" />
          <path class="edge edge-attr" data-ed="belong 客户 clevel" />
          <path class="edge edge-attr" data-ed="belong 订单 oid" />
          <path class="edge edge-attr" data-ed="belong 订单 oamt" />
          <path class="edge edge-attr" data-ed="belong 订单 otime" />
          <path class="edge edge-attr" data-ed="belong 销售明细 sid" />
          <path class="edge edge-attr" data-ed="belong 销售明细 samt" />
          
          <!-- Semantic Edges -->
          <path class="edge edge-sem" data-ed="sem phone→oid" />
          <rect class="sem-label-box" id="sem-box" x="-1000" y="-1000" width="32" height="18" />
          <text class="sem-label-text" id="sem-text" x="-1000" y="-1000">1:N</text>

          <!-- Topo Edges -->
          <path class="edge edge-src-ent" data-ed="ds-oa-customer" marker-end="url(#arrow-gray)" />
          <path class="edge edge-src-ent" data-ed="ds-oa-order" marker-end="url(#arrow-gray)" />
          <path class="edge edge-src-ent" data-ed="ds-up-sale" marker-end="url(#arrow-gray)" />
          
          <path class="edge edge-ent-tsk" data-ed="ts-customer" marker-end="url(#arrow-green)" />
          <path class="edge edge-ent-tsk" data-ed="ts-order" marker-end="url(#arrow-green)" />
        </g>
      </svg>

      <!-- HTML Node Layer -->
      <div class="html-nodes">
        <!-- Sources -->
        <div class="hn hn-src" data-id="ds-oa" style="left:-1000px;top:-1000px"><span class="icon">DB</span> oa_mysql</div>
        <div class="hn hn-src" data-id="ds-pg" style="left:-1000px;top:-1000px"><span class="icon">DB</span> pg_metric</div>
        <div class="hn hn-src" data-id="ds-up" style="left:-1000px;top:-1000px"><span class="icon">FL</span> upload_inbox</div>
        
        <!-- Tasks -->
        <div class="hn hn-task" data-id="task-co" style="left:-1000px;top:-1000px">
          <div class="icon">▶</div>
          <div><span class="title">客户-订单 Task</span><span class="sub">输出作业</span></div>
        </div>

        <!-- Entities -->
        <div class="hn hn-ent entity" data-id="customer" style="left:205px;top:185px">
          <div class="hn-ent-icon">■ 客户</div>
          <div class="hn-ent-meta">源: oa_mysql</div>
          <div class="tooltip">客户核心主数据域</div>
        </div>
        <div class="hn hn-ent entity" data-id="order" style="left:670px;top:285px">
          <div class="hn-ent-icon">■ 订单</div>
          <div class="hn-ent-meta">源: oa_mysql</div>
          <div class="tooltip">交易流水事件</div>
        </div>
        <div class="hn hn-ent entity" data-id="sale" style="left:800px;top:440px">
          <div class="hn-ent-icon">■ 销售明细</div>
          <div class="hn-ent-meta">源: upload_inbox</div>
          <div class="tooltip">手工补充表格</div>
        </div>

        <!-- Attributes -->
        <div class="hn hn-attr id-attr attr" data-id="phone" style="left:155px;top:88px"><span class="icon">🏷</span>客户手机号</div>
        <div class="hn hn-attr attr" data-id="cname" style="left:115px;top:225px"><span class="icon">🏷</span>客户名称</div>
        <div class="hn hn-attr attr" data-id="clevel" style="left:148px;top:310px"><span class="icon">🏷</span>客户等级</div>
        <div class="hn hn-attr id-attr attr" data-id="oid" style="left:608px;top:170px"><span class="icon">🏷</span>订单号</div>
        <div class="hn hn-attr attr" data-id="oamt" style="left:740px;top:278px"><span class="icon">🏷</span>订单金额</div>
        <div class="hn hn-attr attr" data-id="otime" style="left:658px;top:375px"><span class="icon">🏷</span>下单时间</div>
        
        <div class="hn hn-attr id-attr attr" data-id="sid" style="left:742px;top:410px"><span class="icon">🏷</span>销售单号</div>
        <div class="hn hn-attr attr" data-id="samt" style="left:860px;top:420px"><span class="icon">🏷</span>销售金额</div>
      </div>

      <div class="legend" style="pointer-events:none;background:#fff;border-color:#e2e8f0;color:#64748b">
        <span>■ <b>实体</b></span>
        <span>🏷 <b>属性</b></span>
        <span>— <b>归属</b></span>
        <span style="color:#f59e0b">··· <b>语义</b></span>
        <span style="width:1px;height:16px;background:var(--line)"></span>
        <label class="attr-toggle" style="pointer-events:all;color:#64748b"><input type="checkbox" checked onchange="toggleAttrs(this.checked)"><span>显示属性节点</span></label>
      </div>
    </section>"""
html = re.sub(r'<section class="col canvas">.*?</section>', new_canvas, html, flags=re.DOTALL)

# 3. Update SwitchMode & toggleTopo JS
js_logic = """function switchMode(mode){
  document.body.className = mode + '-mode';
  document.getElementById('mode-graph').classList.toggle('active',mode==='graph');
  document.getElementById('mode-topo').classList.toggle('active',mode==='topo');
  
  var left=document.querySelector('.col.src');
  var work=document.querySelector('.work');
  if(mode==='topo'){
    if(left)left.style.display='none';
    work.style.gridTemplateColumns='minmax(0,1fr)';
  }else{
    if(left)left.style.display='';
    work.style.gridTemplateColumns='270px minmax(0,1fr)';
  }
  
  if(typeof toggleTopo==='function') toggleTopo(mode==='topo');
}

function toggleAttrs(show){
  var attrs=document.querySelectorAll('.hn-attr');
  var belongs=document.querySelectorAll('.edge-attr');
  for(var i=0;i<attrs.length;i++) attrs[i].style.display=show?'flex':'none';
  for(var j=0;j<belongs.length;j++) belongs[j].style.display=show?'':'none';
}"""
html = re.sub(r'function switchMode\(mode\).*?function toggleAttrs\(show\)\{.*?\n\}', js_logic, html, flags=re.DOTALL)


topo_logic = """  var topoMode=false;
  window.toggleTopo=function(on){
    topoMode=on;
    if(on){
      // ETL Layout: Source(150) -> Entity(450) -> Attr(600) -> Task(800)
      var pos={
        customer:[450,150],phone:[600,120],cname:[600,165],clevel:[600,210],
        order:[450,300],oid:[600,260],oamt:[600,305],otime:[600,350],
        sale:[450,500],sid:[600,470],samt:[600,520],
        'ds-oa':[150,225], 'ds-pg':[-1000,-1000], 'ds-up':[150,500],
        'task-co':[820,225]
      };
      
      nodes.forEach(n => {
        if(pos[n.id]) { n.x = pos[n.id][0]; n.y = pos[n.id][1]; }
      });
      draw();
    } else {
      kick();
    }
  };
"""
html = re.sub(r'  var topoMode=false;\n  window\.toggleTopo=function\(on\)\{.*?\n  \};\n', topo_logic, html, flags=re.DOTALL)


draw_logic = """  function draw(){
    nodes.forEach(function(n){
      n.el.style.left = n.x + 'px';
      n.el.style.top = n.y + 'px';
    });
    lineEls.forEach(function(L){
      if(!L.na || !L.nb) return;
      var ed = L.src;
      var x1 = L.na.x, y1 = L.na.y, x2 = L.nb.x, y2 = L.nb.y;
      
      if(topoMode) {
        // Curve paths!
        if (L.el.classList.contains('edge-src-ent')) {
          L.el.setAttribute('d', `M ${x1+70} ${y1} C ${x1+150} ${y1}, ${x2-150} ${y2}, ${x2-60} ${y2}`);
        } else if (L.el.classList.contains('edge-ent-tsk')) {
          L.el.setAttribute('d', `M ${x1+60} ${y1} C ${x1+150} ${y1}, ${x2-150} ${y2}, ${x2-90} ${y2}`);
        } else if (L.el.classList.contains('edge-attr')) {
          L.el.setAttribute('d', `M ${x1+60} ${y1} L ${x2-40} ${y2}`);
        } else if (L.el.classList.contains('edge-sem')) {
          L.el.setAttribute('d', `M ${x1} ${y1+20} L ${x2} ${y2-20}`);
          var box = document.getElementById('sem-box');
          var txt = document.getElementById('sem-text');
          if(box && txt) {
            box.setAttribute('x', x1-16); box.setAttribute('y', (y1+y2)/2 - 10);
            txt.setAttribute('x', x1); txt.setAttribute('y', (y1+y2)/2);
          }
        }
      } else {
        // Straight paths for Force Graph
        L.el.setAttribute('d', `M ${x1} ${y1} L ${x2} ${y2}`);
      }
    });
  }"""
html = re.sub(r'  function draw\(\)\{.*?\n  \}', draw_logic, html, flags=re.DOTALL)


# Fix the initialization logic to pull from data-id
init_logic = """  const edges=Array.from(document.querySelectorAll('.edge'));
  const lineEls=edges.map(function(e){
    return {el:e, src:e.dataset.ed, na:null, nb:null};
  });

  const nodeEls=Array.from(document.querySelectorAll('.hn'));
  const nodes=nodeEls.map(function(g){
    let x = parseInt(g.style.left) || 0;
    let y = parseInt(g.style.top) || 0;
    const isEntity=g.classList.contains('entity');
    return {el:g, id:g.dataset.id, x:x, y:y, vx:0, vy:0, r:isEntity?45:26, isEntity:isEntity};
  });

  // Assign edge ends manually since we don't rely on parsed x1/y1 anymore
  lineEls.forEach(L => {
    let a, b;
    if (L.src.includes('ds-oa-customer')) { a='ds-oa'; b='customer'; }
    if (L.src.includes('ds-oa-order')) { a='ds-oa'; b='order'; }
    if (L.src.includes('ds-up-sale')) { a='ds-up'; b='sale'; }
    if (L.src.includes('ts-customer')) { a='customer'; b='task-co'; }
    if (L.src.includes('ts-order')) { a='order'; b='task-co'; }
    if (L.src.includes('sem phone')) { a='phone'; b='oid'; }
    
    if (L.src.includes('belong')) {
      const parts = L.src.split(' ');
      if (parts[1]==='客户') a='customer';
      if (parts[1]==='订单') a='order';
      if (parts[1]==='销售明细') a='sale';
      b = parts[2];
      if (b==='cname'||b==='clevel'||b==='rdate'||b==='oamt'||b==='otime'||b==='sid'||b==='samt') {} 
    }
    
    L.na = nodes.find(n => n.id === a);
    L.nb = nodes.find(n => n.id === b);
  });
"""
html = re.sub(r'  const edges=Array.*?snapEdges\(\);', init_logic, html, flags=re.DOTALL)


with open("assembly-canvas.html", "w", encoding="utf-8") as f:
    f.write(html)
print("Updated!")
