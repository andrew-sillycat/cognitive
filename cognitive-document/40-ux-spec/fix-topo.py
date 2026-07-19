import re
with open("assembly-canvas.html", "r", encoding="utf-8") as f:
    s = f.read()

# Add Task node
if 'data-id="task-co"' not in s:
    task_node = """
          <g class="gn taskout" data-id="task-co" transform="translate(850,225)" style="display:none">
            <rect x="-80" y="-30" width="160" height="60" rx="10" fill="rgba(167,139,250,.1)" stroke="rgba(167,139,250,.5)" stroke-width="2"/>
            <text y="-6" text-anchor="middle" fill="#a78bfa" font-size="13" font-weight="900" pointer-events="none">▶ 客户-订单 Task</text>
            <text y="13" text-anchor="middle" fill="#94a3b8" font-size="9" pointer-events="none">输出作业 / 实例</text>
          </g>
        </g>
"""
    s = s.replace("        </g>\n      </svg>", task_node + "      </svg>")

# Add Task edges
if 'data-ed="ts-customer"' not in s:
    task_edges = """          <line class="g-edge taskout" data-ed="ts-customer" x1="440" y1="140" x2="770" y2="225" style="display:none;stroke:#10b981;stroke-width:2;stroke-dasharray:none" />
          <line class="g-edge taskout" data-ed="ts-order" x1="440" y1="330" x2="770" y2="225" style="display:none;stroke:#10b981;stroke-width:2;stroke-dasharray:none" />
"""
    s = s.replace('          <!-- 数据源→实体 边（拓扑模式可见） -->', task_edges + '          <!-- 数据源→实体 边（拓扑模式可见） -->')

# Rewrite toggleTopo
new_topo = """  window.toggleTopo=function(on){
    topoMode=on;
    // Show/hide DataSource and Task nodes
    document.querySelectorAll('.gn.dsrc').forEach(e => e.style.display = on ? '' : 'none');
    document.querySelectorAll('.gn.taskout').forEach(e => e.style.display = on ? '' : 'none');
    // Show/hide structural edges
    document.querySelectorAll('.g-edge.dsrc').forEach(e => e.style.display = on ? '' : 'none');
    document.querySelectorAll('.g-edge.taskout').forEach(e => e.style.display = on ? '' : 'none');
    
    if(on){
      // 拓扑 ETL: 左侧(数据源 160) → 中间(实体 460) → 外部属性(580) → 右侧(Task 840)
      var pos={
        customer:[460,180],phone:[350,130],cname:[580,140],clevel:[580,220],
        order:[460,330],oid:[350,300],oamt:[580,310],otime:[580,370],
        sale:[460,500],sid:[350,470],samt:[580,500],
        'ds-oa':[160,250], 'ds-pg':[160, -1000], 'ds-up':[160,500],
        'task-co':[840,255]
      };
      document.querySelectorAll('.gn').forEach(n => {
        if(pos[n.dataset.id]) n.setAttribute('transform','translate('+pos[n.dataset.id][0]+','+pos[n.dataset.id][1]+')');
      });
      document.querySelectorAll('.g-edge').forEach(e => {
        var ed = e.dataset.ed || '';
        if(/belong.*phone/.test(ed)){e.setAttribute('x1','350');e.setAttribute('y1','130');e.setAttribute('x2','440');e.setAttribute('y2','170')}
        else if(/belong.*vname/.test(ed)){e.setAttribute('x1','580');e.setAttribute('y1','140');e.setAttribute('x2','480');e.setAttribute('y2','170')}
        else if(/belong.*level/.test(ed)){e.setAttribute('x1','580');e.setAttribute('y1','220');e.setAttribute('x2','480');e.setAttribute('y2','190')}
        else if(/belong.*oid/.test(ed)){e.setAttribute('x1','350');e.setAttribute('y1','300');e.setAttribute('x2','440');e.setAttribute('y2','320')}
        else if(/belong.*amt/.test(ed)){e.setAttribute('x1','580');e.setAttribute('y1','310');e.setAttribute('x2','480');e.setAttribute('y2','320')}
        else if(/belong.*otime/.test(ed)){e.setAttribute('x1','580');e.setAttribute('y1','370');e.setAttribute('x2','480');e.setAttribute('y2','340')}
        else if(/belong.*sid/.test(ed)){e.setAttribute('x1','350');e.setAttribute('y1','470');e.setAttribute('x2','440');e.setAttribute('y2','490')}
        else if(/belong.*samt/.test(ed)){e.setAttribute('x1','580');e.setAttribute('y1','500');e.setAttribute('x2','480');e.setAttribute('y2','500')}
        else if(/sem/.test(ed)){
          e.setAttribute('x1','350');e.setAttribute('y1','130');e.setAttribute('x2','350');e.setAttribute('y2','300');
          const lbl = e.nextElementSibling; if(lbl){lbl.setAttribute('x','350');lbl.setAttribute('y','215')}
        }
        else if(/ds-oa-customer/.test(ed)){e.setAttribute('x1','230');e.setAttribute('y1','250');e.setAttribute('x2','418');e.setAttribute('y2','180')}
        else if(/ds-oa-order/.test(ed)){e.setAttribute('x1','230');e.setAttribute('y1','250');e.setAttribute('x2','418');e.setAttribute('y2','330')}
        else if(/ds-up/.test(ed)){e.setAttribute('x1','230');e.setAttribute('y1','500');e.setAttribute('x2','418');e.setAttribute('y2','500')}
        else if(/ts-customer/.test(ed)){e.setAttribute('x1','502');e.setAttribute('y1','180');e.setAttribute('x2','760');e.setAttribute('y2','255')}
        else if(/ts-order/.test(ed)){e.setAttribute('x1','502');e.setAttribute('y1','330');e.setAttribute('x2','760');e.setAttribute('y2','255')}
      });
    }else{
      var all=document.querySelectorAll('.gn');
      for(var i=0;i<all.length;i++){
        var n=all[i],id=n.dataset.id;
        if(id==='ds-oa' || id==='ds-pg' || id==='ds-up' || id==='task-co') n.setAttribute('transform','translate(-1000,-1000)');
      }
      kick();
    }
  };"""

s = re.sub(r'  window\.toggleTopo=function\(on\)\{.*?(?=\n  const edges=Array)', new_topo, s, flags=re.DOTALL)

with open("assembly-canvas.html", "w", encoding="utf-8") as f:
    f.write(s)
print("Updated assembly-canvas.html")
