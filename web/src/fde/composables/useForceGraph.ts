import { onBeforeUnmount, watch, type Ref } from 'vue'

export interface ForceNode {
  id: string
  label: string
  type: 'entity' | 'source' | 'category'
  color: string
  r: number
  health?: 'good' | 'gap' | 'missing'
  s?: string
  meta?: string
  domain?: string
}

export interface ForceLink {
  s: string
  t: string
  label: string
  kind: 'rel' | 'source' | 'gap' | 'classify' | 'ref'
}

export interface ForceGraphOptions {
  marker?: string
  layered?: boolean
  onSelect?: (id: string) => void
}

interface InternalNode extends ForceNode {
  x: number
  y: number
  vx: number
  vy: number
  el?: SVGGElement
  elc?: SVGElement
  fixed?: boolean
}

interface InternalLink extends ForceLink {
  el?: SVGLineElement
  elt?: SVGTextElement
}

interface ForceState {
  nodes: InternalNode[]
  links: InternalLink[]
  idx: Record<string, InternalNode>
  nbr: Record<string, Set<string>>
  view: { x: number; y: number; k: number }
  alpha: number
  drag: { node: InternalNode; moved: number } | null
  hover: string | null
  raf: number
  W: number
  H: number
  root: SVGGElement | null
  destroyed: boolean
  onSelect: ((id: string) => void) | null
}

const SVGNS = 'http://www.w3.org/2000/svg'

function svgel<K extends keyof SVGElementTagNameMap>(tag: K, attrs: Record<string, string | undefined>): SVGElementTagNameMap[K] {
  const e = document.createElementNS(SVGNS, tag) as SVGElementTagNameMap[K]
  for (const k in attrs) { const v = attrs[k]; if (v != null) e.setAttribute(k, v) }
  return e
}

export function useForceGraph(
  svgRef: Ref<SVGSVGElement | null>,
  boardRef: Ref<HTMLElement | null>,
  nodesSource: Ref<ForceNode[]>,
  linksSource: Ref<ForceLink[]>,
  opts: ForceGraphOptions = {}
) {
  let st: ForceState | null = null

  function init() {
    const svgEl = svgRef.value
    const boxEl = boardRef.value
    if (!svgEl || !boxEl) return
    if (st && !st.destroyed) destroy()

    const nodes = nodesSource.value
    const links = linksSource.value

    const W = Math.max(boxEl.clientWidth || 0, 900)
    const H = Math.max(boxEl.clientHeight || 0, 720)
    svgEl.setAttribute('viewBox', `0 0 ${W} ${H}`)

    const internalNodes: InternalNode[] = nodes.map((n, i) => {
      const a = i * 2.399 + 0.25
      const rr = n.type === 'source' ? 180 : n.type === 'entity' ? 160 : 80 + Math.sqrt(i + 1) * 20
      return {
        ...n,
        x: W / 2 + Math.cos(a) * rr,
        y: H / 2 + Math.sin(a) * rr * 0.6,
        vx: 0,
        vy: 0
      }
    })

    const internalLinks: InternalLink[] = links.map(l => ({ ...l }))
    const idx: Record<string, InternalNode> = Object.fromEntries(internalNodes.map(n => [n.id, n]))
    const nbr: Record<string, Set<string>> = {}
    for (const l of internalLinks) {
      ;(nbr[l.s] || (nbr[l.s] = new Set())).add(l.t)
      ;(nbr[l.t] || (nbr[l.t] = new Set())).add(l.s)
    }

    st = {
      nodes: internalNodes,
      links: internalLinks,
      idx,
      nbr,
      view: { x: 0, y: 0, k: 1 },
      alpha: 0,
      drag: null,
      hover: null,
      raf: 0,
      W,
      H,
      root: null,
      destroyed: false,
      onSelect: opts.onSelect || null
    }

    buildDOM(svgEl)
    bindEvents(svgEl, boxEl)
    kick(1)
  }

  function buildDOM(svgEl: SVGSVGElement) {
    if (!st) return
    svgEl.innerHTML = ''
    const markerId = 'fg-arrow-' + (opts.marker || 'default')
    const defs = svgel('defs', {})
    defs.innerHTML = `<marker id="${markerId}" markerWidth="9" markerHeight="9" refX="8" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L0,7 L8,3.5 z" fill="rgba(127,140,141,.65)"/></marker>`
    svgEl.appendChild(defs)

    const root = svgel('g', {})
    st.root = root
    const gl = svgel('g', {})
    const gn = svgel('g', {})

    for (const l of st.links) {
      const stroke =
        l.kind === 'source' ? 'rgba(224,148,75,.5)' :
        l.kind === 'gap' ? 'rgba(224,148,75,.8)' :
        l.kind === 'ref' ? 'rgba(127,140,141,.45)' :
        l.kind === 'classify' ? 'rgba(168,155,140,.55)' :
        'rgba(181,122,78,.55)'
      const sw = l.kind === 'gap' ? '2.2' : l.kind === 'ref' ? '1.3' : l.kind === 'classify' ? '1.5' : '2'
      const dash = (l.kind === 'gap' || l.kind === 'ref' || l.kind === 'classify')
        ? (l.kind === 'gap' ? '8 6' : '5 4')
        : ''
      l.el = svgel('line', {
        class: 'fg-glink',
        stroke,
        'stroke-width': sw,
        'stroke-dasharray': dash,
        'marker-end': `url(#${markerId})`
      })
      gl.appendChild(l.el)
      l.elt = svgel('text', {
        class: 'fg-glabel-edge',
        'font-size': '10',
        fill: '#7F8C8D',
        'text-anchor': 'middle'
      })
      l.elt.textContent = l.label
      gl.appendChild(l.elt)
    }

    for (const n of st.nodes) {
      const g = svgel('g', { class: 'fg-gnode', 'data-id': n.id })
      const core = svgel('g', { class: 'fg-core' })
      const fillOp = n.type === 'source' ? '0.95' : '0.20'
      const fill = n.type === 'source' ? '#FFFFFF' : n.color

      if (n.type === 'category') {
        const s = n.r * 1.15
        const dia = svgel('rect', {
          x: String(-s / 2), y: String(-s / 2),
          width: String(s), height: String(s),
          rx: '4', fill, 'fill-opacity': '0.22',
          stroke: n.color, 'stroke-width': '1.8',
          transform: 'rotate(45)'
        })
        core.appendChild(dia)
        n.elc = dia
      } else {
        const c = svgel('circle', {
          r: String(n.r), fill, 'fill-opacity': fillOp,
          stroke: n.color, 'stroke-width': '1.5'
        })
        core.appendChild(c)
        n.elc = c
        if (n.type === 'entity') {
          const dot = svgel('circle', { r: '4', cy: '-6', fill: n.color })
          core.appendChild(dot)
        }
      }
      g.appendChild(core)

      const lb = svgel('text', {
        class: 'fg-label',
        'font-size': n.type === 'source' ? '11' : '12',
        'font-weight': '800',
        'text-anchor': 'middle',
        y: String((n.type === 'category' ? n.r * 1.3 : n.r) + 14)
      })
      lb.textContent = n.label
      g.appendChild(lb)

      if (n.type === 'entity' && n.health) {
        const meta = svgel('text', {
          class: 'fg-label', 'font-size': '9', 'text-anchor': 'middle',
          y: String(n.r + 27), fill: n.color
        })
        meta.textContent = n.health === 'good' ? '● 正常' : n.health === 'gap' ? '△ 有缺口' : '! 待配置'
        g.appendChild(meta)
      } else if (n.s) {
        const meta = svgel('text', {
          class: 'fg-label', 'font-size': '9', 'text-anchor': 'middle',
          y: String((n.type === 'category' ? n.r * 1.3 : n.r) + 27), fill: n.color
        })
        meta.textContent = n.s
        g.appendChild(meta)
      }

      n.el = g as unknown as SVGGElement
      gn.appendChild(g)
    }

    root.appendChild(gl)
    root.appendChild(gn)
    svgEl.appendChild(root)
    applyView()
  }

  function applyView() {
    if (st?.root) st.root.setAttribute('transform', `translate(${st.view.x},${st.view.y}) scale(${st.view.k})`)
  }

  function kick(a: number) {
    if (!st || st.destroyed) return
    st.alpha = Math.max(st.alpha, a)
    if (!st.raf) st.raf = requestAnimationFrame(loop)
  }

  function loop() {
    if (!st) return
    st.raf = 0
    step()
    draw()
    if (st.alpha > 0.01 || st.drag) st.raf = requestAnimationFrame(loop)
  }

  function step() {
    if (!st) return
    const a = Math.min(st.alpha, 1)
    const N = st.nodes

    for (const l of st.links) {
      const s = st.idx[l.s], t = st.idx[l.t]
      if (!s || !t) continue
      const dx = t.x - s.x, dy = t.y - s.y, d = Math.hypot(dx, dy) || 1
      const rest = l.kind === 'source' ? 180 : l.kind === 'ref' ? 150 : 160
      const f = (d - rest) * 0.008 * a
      s.vx += dx / d * f; s.vy += dy / d * f
      t.vx -= dx / d * f; t.vy -= dy / d * f
    }

    for (let i = 0; i < N.length; i++) {
      for (let j = i + 1; j < N.length; j++) {
        const p = N[i]!, q = N[j]!
        let dx = q.x - p.x, dy = q.y - p.y, d2 = dx * dx + dy * dy
        if (d2 < 1) { dx = 0.5; dy = 0.5; d2 = 1 }
        const d = Math.sqrt(d2)
        if (d2 < 76000) {
          const f = 1900 * a / d2
          p.vx -= dx / d * f; p.vy -= dy / d * f
          q.vx += dx / d * f; q.vy += dy / d * f
        }
        const minD = p.r + q.r + 50
        if (d < minD) {
          const push = (minD - d) * 0.55 * Math.min(a * 3, 1)
          const ux = dx / d, uy = dy / d
          if (!(st.drag && st.drag.node === p) && !p.fixed) { p.x -= ux * push; p.y -= uy * push }
          if (!(st.drag && st.drag.node === q) && !q.fixed) { q.x += ux * push; q.y += uy * push }
        }
      }
    }

    for (const n of N) {
      if ((st.drag && st.drag.node === n) || n.fixed) { n.vx = 0; n.vy = 0; continue }
      if (opts.layered) {
        const targetY = n.type === 'category' ? st.H * 0.35 : n.type === 'source' ? st.H * 0.65 : st.H * 0.5
        const cxPull = 0.002
        n.vx += (st.W / 2 - n.x) * cxPull * a
        n.vy += (targetY - n.y) * 0.0015 * a
        n.x += n.vx *= 0.86
        n.y += n.vy *= 0.86
      } else {
        n.vx += (st.W / 2 - n.x) * 0.0016 * a
        n.vy += (st.H / 2 - n.y) * 0.0016 * a
        n.x += n.vx *= 0.86
        n.y += n.vy *= 0.86
      }
    }
    st.alpha *= st.drag ? 1 : 0.965
  }

  function draw() {
    if (!st) return
    for (const l of st.links) {
      const s = st.idx[l.s], t = st.idx[l.t]
      if (!s || !t) continue
      const dx = t.x - s.x, dy = t.y - s.y, d = Math.hypot(dx, dy) || 1
      const ux = dx / d, uy = dy / d
      const sr = s.r + 3, tr = t.r + 5
      const x1 = s.x + ux * sr, y1 = s.y + uy * sr
      const x2 = t.x - ux * tr, y2 = t.y - uy * tr
      l.el?.setAttribute('x1', x1.toFixed(1)); l.el?.setAttribute('y1', y1.toFixed(1))
      l.el?.setAttribute('x2', x2.toFixed(1)); l.el?.setAttribute('y2', y2.toFixed(1))
      l.elt?.setAttribute('x', ((x1 + x2) / 2).toFixed(1))
      l.elt?.setAttribute('y', ((y1 + y2) / 2 - 5).toFixed(1))
    }
    for (const n of st.nodes) {
      n.el?.setAttribute('transform', `translate(${n.x.toFixed(1)},${n.y.toFixed(1)})`)
    }
  }

  function point(ev: PointerEvent, boxEl: HTMLElement): { x: number; y: number; px: number; py: number } {
    if (!st) return { x: 0, y: 0, px: 0, py: 0 }
    const r = boxEl.getBoundingClientRect()
    const sx = st.W / r.width, sy = st.H / r.height
    const px = (ev.clientX - r.left) * sx
    const py = (ev.clientY - r.top) * sy
    return { x: (px - st.view.x) / st.view.k, y: (py - st.view.y) / st.view.k, px, py }
  }

  function setHover(id: string | null) {
    if (!st || st.hover === id) return
    st.hover = id
    if (!id) {
      for (const n of st.nodes) { n.el?.classList.remove('dim', 'pop') }
      for (const l of st.links) { l.el?.classList.remove('dim', 'lit'); l.elt?.classList.remove('dim') }
      return
    }
    const nb = st.nbr[id] || new Set()
    for (const n of st.nodes) {
      const on = n.id === id || nb.has(n.id)
      n.el?.classList.toggle('dim', !on)
      n.el?.classList.toggle('pop', n.id === id)
    }
    for (const l of st.links) {
      const adj = l.s === id || l.t === id
      l.el?.classList.toggle('dim', !adj)
      l.el?.classList.toggle('lit', adj)
      l.elt?.classList.toggle('dim', !adj)
    }
  }

  function bindEvents(svgEl: SVGSVGElement, boxEl: HTMLElement) {
    if (!st) return

    svgEl.addEventListener('pointerdown', (ev: PointerEvent) => {
      if (!st) return
      const g = (ev.target as Element).closest('.fg-gnode') as SVGGElement | null
      if (g) {
        const n = st.idx[g.dataset.id || '']
        if (n) {
          st.drag = { node: n, moved: 0 }
          n.el?.classList.add('dragging')
          kick(0.7)
          try { svgEl.setPointerCapture(ev.pointerId) } catch (_) { /* noop */ }
        }
      }
    })

    svgEl.addEventListener('pointermove', (ev: PointerEvent) => {
      if (!st) return
      if (st.drag) {
        const pt = point(ev, boxEl)
        const n = st.drag.node
        st.drag.moved += Math.abs(pt.x - n.x) + Math.abs(pt.y - n.y)
        n.x = pt.x; n.y = pt.y; n.vx = 0; n.vy = 0
        kick(0.5)
      } else {
        const g = (ev.target as Element).closest('.fg-gnode') as SVGGElement | null
        setHover(g ? (g.dataset.id || null) : null)
      }
    })

    const end = () => {
      if (!st || !st.drag) return
      st.drag.node.el?.classList.remove('dragging')
      if (st.drag.moved < 5) {
        if (st.onSelect) st.onSelect(st.drag.node.id)
      } else {
        st.drag.node.fixed = true
      }
      st.drag = null
      kick(0.2)
    }
    svgEl.addEventListener('pointerup', end)
    svgEl.addEventListener('pointercancel', end)
    svgEl.addEventListener('pointerleave', () => setHover(null))

    svgEl.addEventListener('wheel', (ev: WheelEvent) => {
      if (!st) return
      ev.preventDefault()
      const pt = point(ev as unknown as PointerEvent, boxEl)
      const k2 = Math.max(0.38, Math.min(2.6, st.view.k * Math.exp(-ev.deltaY * 0.0016)))
      st.view.x = pt.px - pt.x * k2
      st.view.y = pt.py - pt.y * k2
      st.view.k = k2
      applyView()
    }, { passive: false })
  }

  function destroy() {
    if (!st) return
    st.destroyed = true
    if (st.raf) cancelAnimationFrame(st.raf)
    st.raf = 0
    st = null
  }

  watch([nodesSource, linksSource], () => {
    if (nodesSource.value.length > 0) init()
  }, { immediate: true })

  onBeforeUnmount(destroy)

  return { kick, destroy, init }
}
