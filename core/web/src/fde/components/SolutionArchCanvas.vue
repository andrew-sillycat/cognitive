<template>
  <div class="arch-workspace" data-testid="solution-arch-view">
    <!-- Top Palantir-style Architecture Toolbar -->
    <div class="arch-toolbar">
      <div class="arch-summary-strip" aria-label="全栈架构资源态势">
        <span class="stat-chip live" data-testid="arch-stat-live">
          <span class="dot"></span>
          <span>活资源 {{ graph.live_resource_count }}</span>
        </span>
        <span class="stat-chip planned" data-testid="arch-stat-component">
          <span>计划组件 {{ graph.component_count }}</span>
        </span>
        <span class="stat-chip concept" data-testid="arch-stat-concept">
          <span>概念占位 {{ graph.concept_count }}</span>
        </span>
        <span v-if="graph.drift_node_count > 0" class="stat-chip drift" data-testid="arch-stat-drift">
          <span>线上偏离 {{ graph.drift_node_count }}</span>
        </span>
        <span
          v-if="graph.invalid_edge_count > 0"
          class="stat-chip invalid"
          data-testid="arch-stat-invalid-edges"
        >
          <span>非法连线 {{ graph.invalid_edge_count }}</span>
        </span>
        <span
          v-if="graph.unverified_ai_count > 0"
          class="stat-chip ai-warn"
          data-testid="arch-stat-unverified-ai"
        >
          <span>待核实 AI 节点 {{ graph.unverified_ai_count }}</span>
        </span>
      </div>

      <div class="arch-controls">
        <template v-if="canWrite">
          <button
            type="button"
            class="tool-btn"
            :class="{ active: composerMode === 'node' && nodeForm.tier === 'concept' }"
            data-testid="add-concept-node-btn"
            @click="openNodeComposer('concept')"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8" stroke-dasharray="3 3" /><path d="M12 8v8M8 12h8" /></svg>
            <span>概念 Concept</span>
          </button>
          <button
            type="button"
            class="tool-btn"
            :class="{ active: composerMode === 'node' && nodeForm.tier === 'component' }"
            data-testid="add-component-node-btn"
            @click="openNodeComposer('component')"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="5" width="16" height="14" rx="2" /><path d="M12 8v8M8 12h8" /></svg>
            <span>组件 Component</span>
          </button>
          <button
            type="button"
            class="tool-btn"
            :class="{ active: composerMode === 'node' && nodeForm.tier === 'resource' }"
            data-testid="add-resource-node-btn"
            @click="openNodeComposer('resource')"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 4 7.5v9L12 21l8-4.5v-9L12 3Z" /><path d="m9 12 2 2 4-4" /></svg>
            <span>活资源 Resource</span>
          </button>
          <button
            type="button"
            class="tool-btn"
            :class="{ active: composerMode === 'edge' }"
            data-testid="add-arch-edge-btn"
            @click="toggleEdgeComposer"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="6" cy="12" r="2.5" /><circle cx="18" cy="12" r="2.5" /><path d="M8.5 12h7m-2.5-2.5L15.5 12 13 14.5" /></svg>
            <span>新增连线</span>
          </button>
        </template>

        <label class="validity-toggle" data-testid="toggle-edge-validity">
          <input v-model="edgeValidityEnabled" type="checkbox" />
          <span>Edge Validity 连线校验</span>
        </label>

        <button
          v-if="primarySceneView"
          type="button"
          class="tool-btn launch"
          :class="primarySceneView.status"
          data-testid="launch-executable-sceneview-btn"
          @click="emit('navigateResource', primarySceneView.nav_target)"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 9h18M9 9v11m4-6 3 2-3 2v-4Z" /></svg>
          <span>{{ primarySceneView.status === 'live' ? '打开可执行工作台 ↗' : '查看场景视图目录 ↗' }}</span>
        </button>
      </div>
    </div>

    <!-- Inline Node / Edge Composer Bar (Non-Modal Operate Workflow) -->
    <form
      v-if="composerMode === 'node' && canWrite"
      class="arch-composer"
      data-testid="arch-node-composer"
      @submit.prevent="submitNewNode"
    >
      <div class="composer-fields">
        <label>
          <span>节点演进态</span>
          <select v-model="nodeForm.tier" data-testid="arch-node-tier-select">
            <option value="concept">Concept · 概念占位</option>
            <option value="component">Component · 计划组件</option>
            <option value="resource">Resource · 绑定已有活资源</option>
          </select>
        </label>
        <label>
          <span>平台组件类别</span>
          <select v-model="nodeForm.category" data-testid="arch-node-category-select">
            <option value="dataset">物理数据集 (Dataset)</option>
            <option value="material">作业原件槽 (Material)</option>
            <option value="object">本体业务对象 (Object)</option>
            <option value="link">本体关系类型 (Link Type)</option>
            <option value="function_rule">函数与守卫规则 (Function / Rule)</option>
            <option value="agent">AIP 智能体 (AIP Agent)</option>
            <option value="scene_view">可执行场景工作台 (SceneView)</option>
            <option value="action">受控业务动作 (Action)</option>
            <option value="user_group">业务岗位角色组 (User Group)</option>
            <option value="external_system">外部集成系统 (External)</option>
          </select>
        </label>
        <label v-if="nodeForm.tier === 'resource' && bindableResources.length > 0">
          <span>选择已存在资源</span>
          <select v-model="nodeForm.resourceRef" data-testid="arch-node-resource-select" @change="onPickExistingResource">
            <option value="">请选择平台资源…</option>
            <option v-for="opt in bindableResources" :key="opt.id" :value="opt.id">{{ opt.label }} ({{ opt.id }})</option>
          </select>
        </label>
        <label class="grow">
          <span>节点名称</span>
          <input
            v-model.trim="nodeForm.label"
            type="text"
            required
            placeholder="例如：企业现金流压力预测模型"
            data-testid="arch-node-label-input"
          />
        </label>
        <label class="grow">
          <span>职责说明（可选）</span>
          <input v-model.trim="nodeForm.description" type="text" placeholder="说明该节点输入输出或架构边界" />
        </label>
        <label class="checkbox-inline">
          <input v-model="nodeForm.aiDraft" type="checkbox" data-testid="arch-node-aidraft-checkbox" />
          <span>标为 AI 草稿（待核实）</span>
        </label>
      </div>
      <div class="composer-btns">
        <button type="submit" class="btn-primary" :disabled="saving || !nodeForm.label" data-testid="confirm-add-arch-node">
          加入方案图
        </button>
        <button type="button" class="btn-ghost" @click="composerMode = ''">取消</button>
      </div>
    </form>

    <form
      v-else-if="composerMode === 'edge' && canWrite"
      class="arch-composer"
      data-testid="arch-edge-composer"
      @submit.prevent="submitNewEdge"
    >
      <div class="composer-fields">
        <label class="grow">
          <span>起点节点</span>
          <select v-model="edgeForm.fromNodeId" required data-testid="arch-edge-from-select">
            <option value="">选择上游节点…</option>
            <option v-for="n in graph.nodes" :key="n.id" :value="n.id">[{{ categoryShort(n.category) }}] {{ n.label }}</option>
          </select>
        </label>
        <label class="grow">
          <span>终点节点</span>
          <select v-model="edgeForm.toNodeId" required data-testid="arch-edge-to-select">
            <option value="">选择下游节点…</option>
            <option v-for="n in graph.nodes" :key="n.id" :value="n.id">[{{ categoryShort(n.category) }}] {{ n.label }}</option>
          </select>
        </label>
        <label class="grow">
          <span>依赖语义标签</span>
          <input v-model.trim="edgeForm.label" type="text" placeholder="例如：受控触发 / 事实订阅" data-testid="arch-edge-label-input" />
        </label>
        <label class="checkbox-inline">
          <input v-model="edgeForm.conceptual" type="checkbox" />
          <span>纯概念示意连线</span>
        </label>
      </div>
      <div class="composer-btns">
        <button
          type="submit"
          class="btn-primary"
          :disabled="saving || !edgeForm.fromNodeId || !edgeForm.toNodeId || edgeForm.fromNodeId === edgeForm.toNodeId"
          data-testid="confirm-add-arch-edge"
        >
          创建连线
        </button>
        <button type="button" class="btn-ghost" @click="composerMode = ''">取消</button>
      </div>
    </form>

    <!-- Main Layered Groups Canvas + Right Inspector -->
    <div class="arch-body">
      <div ref="scrollArea" class="arch-scroll" @scroll="scheduleMeasure">
        <div ref="boardEl" class="arch-board" data-testid="solution-arch-canvas">
          <!-- Dynamic Measured SVG Connection & Edge Validity Overlay -->
          <svg
            class="arch-svg"
            data-testid="solution-arch-svg"
            :width="svgBox.width || undefined"
            :height="svgBox.height || undefined"
            :viewBox="svgBox.width ? `0 0 ${svgBox.width} ${svgBox.height}` : undefined"
          >
            <defs>
              <marker id="arch-arrow-normal" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto">
                <path d="M1 1.5 8.5 5 1 8.5" fill="none" stroke="var(--wire-flow)" stroke-width="1.6" />
              </marker>
              <marker id="arch-arrow-proposal" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6" markerHeight="6" orient="auto">
                <path d="M1 1.5 8.5 5 1 8.5" fill="none" stroke="var(--teal)" stroke-width="1.6" />
              </marker>
              <marker id="arch-arrow-invalid" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto">
                <path d="M1 1.5 8.5 5 1 8.5" fill="none" stroke="var(--amber-border)" stroke-width="1.8" />
              </marker>
            </defs>

            <g
              v-for="re in renderedArchEdges"
              :key="re.edge.id"
              class="arch-edge-group"
              :class="{
                invalid: !re.edge.valid && edgeValidityEnabled,
                selected: selectedEdgeId === re.edge.id,
                dimmed: Boolean(selectedNodeId && re.edge.from_node_id !== selectedNodeId && re.edge.to_node_id !== selectedNodeId),
              }"
              :data-edge-id="re.edge.id"
              :data-edge-valid="String(re.edge.valid)"
              @click.stop="selectEdge(re.edge)"
            >
              <path class="edge-hit" :d="re.d" />
              <path
                class="edge-stroke"
                :class="[re.edge.kind, { invalid: !re.edge.valid && edgeValidityEnabled, conceptual: re.edge.conceptual }]"
                :d="re.d"
                :marker-end="!re.edge.valid && edgeValidityEnabled
                  ? 'url(#arch-arrow-invalid)'
                  : re.edge.kind === 'proposal'
                    ? 'url(#arch-arrow-proposal)'
                    : 'url(#arch-arrow-normal)'"
              />
              <g
                v-if="(!re.edge.valid && edgeValidityEnabled) || re.edge.custom || selectedEdgeId === re.edge.id"
                :transform="`translate(${re.midX}, ${re.midY})`"
              >
                <rect
                  class="edge-pill-bg"
                  :class="{ invalid: !re.edge.valid && edgeValidityEnabled }"
                  :x="-Math.max(40, (re.pillText.length * 6.2 + 16) / 2)"
                  y="-10"
                  :width="Math.max(80, re.pillText.length * 6.2 + 16)"
                  height="20"
                  rx="10"
                />
                <text class="edge-pill-text" :class="{ invalid: !re.edge.valid && edgeValidityEnabled }" text-anchor="middle" dy="3.5">
                  {{ re.pillText }}
                </text>
              </g>
            </g>
          </svg>

          <!-- Three Palantir-Style Logical Architecture Groups -->
          <div class="arch-groups-grid">
            <!-- GROUP 1: Data & Material Integration (Col 1) -->
            <section class="arch-group-box group-data" data-testid="arch-group-data">
              <header class="group-head">
                <div class="group-title-row">
                  <h3>{{ groupMeta('data_integration').name }}</h3>
                  <span class="group-count">{{ nodesByColumn(1).length }} 项</span>
                </div>
                <p>{{ groupMeta('data_integration').description }}</p>
              </header>
              <div class="group-columns single">
                <div class="arch-col">
                  <div class="col-caption">数据集与原件槽位</div>
                  <article
                    v-for="node in nodesByColumn(1)"
                    :key="node.id"
                    class="arch-node-card"
                    :class="[`tier-${node.tier}`, `health-${node.health}`, { selected: selectedNodeId === node.id, highlighted: highlightedNodeId === node.id }]"
                    :data-arch-node-id="node.id"
                    tabindex="0"
                    @click="selectNode(node)"
                    @keydown.enter.prevent="selectNode(node)"
                  >
                    <div class="node-top">
                      <span class="cat-icon" :class="node.category" aria-hidden="true">
                        <svg viewBox="0 0 24 24"><path :d="categoryIconPath(node.category)" /></svg>
                      </span>
                      <span class="node-subtitle">{{ node.subtitle }}</span>
                      <span class="health-badge" :class="node.health">{{ healthLabel(node) }}</span>
                    </div>
                    <strong class="node-title">{{ node.label }}</strong>
                    <p v-if="node.description" class="node-desc">{{ node.description }}</p>
                    <div v-if="node.metrics?.length" class="node-metrics">
                      <span v-for="m in node.metrics" :key="m">{{ m }}</span>
                    </div>
                  </article>
                </div>
              </div>
            </section>

            <!-- GROUP 2: Ontology, Functions & AIP Agents (Cols 2 & 3) -->
            <section class="arch-group-box group-ontology" data-testid="arch-group-ontology">
              <header class="group-head">
                <div class="group-title-row">
                  <h3>{{ groupMeta('ontology_logic').name }}</h3>
                  <span class="group-count">{{ nodesByColumn(2).length + nodesByColumn(3).length }} 项</span>
                </div>
                <p>{{ groupMeta('ontology_logic').description }}</p>
              </header>
              <div class="group-columns dual">
                <div class="arch-col">
                  <div class="col-caption">业务对象与承载关系</div>
                  <article
                    v-for="node in nodesByColumn(2)"
                    :key="node.id"
                    class="arch-node-card"
                    :class="[`tier-${node.tier}`, `health-${node.health}`, { selected: selectedNodeId === node.id, highlighted: highlightedNodeId === node.id }]"
                    :data-arch-node-id="node.id"
                    tabindex="0"
                    @click="selectNode(node)"
                    @keydown.enter.prevent="selectNode(node)"
                  >
                    <div class="node-top">
                      <span class="cat-icon" :class="node.category" aria-hidden="true">
                        <svg viewBox="0 0 24 24"><path :d="categoryIconPath(node.category)" /></svg>
                      </span>
                      <span class="node-subtitle">{{ node.subtitle }}</span>
                      <span class="health-badge" :class="node.health">{{ healthLabel(node) }}</span>
                    </div>
                    <strong class="node-title">{{ node.label }}</strong>
                    <p v-if="node.description" class="node-desc">{{ node.description }}</p>
                    <div v-if="node.metrics?.length" class="node-metrics">
                      <span v-for="m in node.metrics" :key="m">{{ m }}</span>
                    </div>
                  </article>
                </div>

                <div class="arch-col">
                  <div class="col-caption">守卫规则与 AIP 智能体</div>
                  <article
                    v-for="node in nodesByColumn(3)"
                    :key="node.id"
                    class="arch-node-card"
                    :class="[`tier-${node.tier}`, `health-${node.health}`, { selected: selectedNodeId === node.id, highlighted: highlightedNodeId === node.id }]"
                    :data-arch-node-id="node.id"
                    tabindex="0"
                    @click="selectNode(node)"
                    @keydown.enter.prevent="selectNode(node)"
                  >
                    <div class="node-top">
                      <span class="cat-icon" :class="node.category" aria-hidden="true">
                        <svg viewBox="0 0 24 24"><path :d="categoryIconPath(node.category)" /></svg>
                      </span>
                      <span class="node-subtitle">{{ node.subtitle }}</span>
                      <span class="health-badge" :class="node.health">{{ healthLabel(node) }}</span>
                    </div>
                    <strong class="node-title">{{ node.label }}</strong>
                    <p v-if="node.description" class="node-desc">{{ node.description }}</p>
                    <div v-if="node.metrics?.length" class="node-metrics">
                      <span v-for="m in node.metrics" :key="m">{{ m }}</span>
                    </div>
                  </article>
                </div>
              </div>
            </section>

            <!-- GROUP 3: Executable SceneViews, User Groups & Controlled Actions (Cols 4 & 5) -->
            <section class="arch-group-box group-operations" data-testid="arch-group-operations">
              <header class="group-head">
                <div class="group-title-row">
                  <h3>{{ groupMeta('operations_closing').name }}</h3>
                  <span class="group-count">{{ nodesByColumn(4).length + nodesByColumn(5).length }} 项</span>
                </div>
                <p>{{ groupMeta('operations_closing').description }}</p>
              </header>
              <div class="group-columns dual">
                <div class="arch-col">
                  <div class="col-caption">可执行场景工作台</div>
                  <article
                    v-for="node in nodesByColumn(4)"
                    :key="node.id"
                    class="arch-node-card is-workbench"
                    :class="[`tier-${node.tier}`, `health-${node.health}`, { selected: selectedNodeId === node.id, highlighted: highlightedNodeId === node.id }]"
                    :data-arch-node-id="node.id"
                    tabindex="0"
                    @click="selectNode(node)"
                    @keydown.enter.prevent="selectNode(node)"
                  >
                    <div class="node-top">
                      <span class="cat-icon" :class="node.category" aria-hidden="true">
                        <svg viewBox="0 0 24 24"><path :d="categoryIconPath(node.category)" /></svg>
                      </span>
                      <span class="node-subtitle">{{ node.subtitle }}</span>
                      <span class="health-badge" :class="node.health">{{ healthLabel(node) }}</span>
                    </div>
                    <strong class="node-title">{{ node.label }}</strong>
                    <p v-if="node.description" class="node-desc">{{ node.description }}</p>
                    <div v-if="node.metrics?.length" class="node-metrics">
                      <span v-for="m in node.metrics" :key="m">{{ m }}</span>
                    </div>
                    <button
                      v-if="node.nav_target"
                      type="button"
                      class="workbench-inline-btn"
                      @click.stop="emit('navigateResource', node.nav_target)"
                    >
                      <span>{{ node.health === 'live' ? '进入在办实例队列 ↗' : '查看场景视图 ↗' }}</span>
                    </button>
                  </article>
                </div>

                <div class="arch-col">
                  <div class="col-caption">岗位角色组与受控动作</div>
                  <article
                    v-for="node in nodesByColumn(5)"
                    :key="node.id"
                    class="arch-node-card"
                    :class="[`tier-${node.tier}`, `health-${node.health}`, { selected: selectedNodeId === node.id, highlighted: highlightedNodeId === node.id }]"
                    :data-arch-node-id="node.id"
                    tabindex="0"
                    @click="selectNode(node)"
                    @keydown.enter.prevent="selectNode(node)"
                  >
                    <div class="node-top">
                      <span class="cat-icon" :class="node.category" aria-hidden="true">
                        <svg viewBox="0 0 24 24"><path :d="categoryIconPath(node.category)" /></svg>
                      </span>
                      <span class="node-subtitle">{{ node.subtitle }}</span>
                      <span class="health-badge" :class="node.health">{{ healthLabel(node) }}</span>
                    </div>
                    <strong class="node-title">{{ node.label }}</strong>
                    <p v-if="node.description" class="node-desc">{{ node.description }}</p>
                    <div v-if="node.metrics?.length" class="node-metrics">
                      <span v-for="m in node.metrics" :key="m">{{ m }}</span>
                    </div>
                  </article>
                </div>
              </div>
            </section>
          </div>
        </div>
      </div>

      <!-- Right Architecture Node / Edge Inspector -->
      <aside v-if="selectedNode || selectedEdge" class="arch-inspector" data-testid="arch-inspector">
        <template v-if="selectedNode">
          <div class="insp-head">
            <div>
              <h4>{{ selectedNode.label }}</h4>
              <small>{{ selectedNode.subtitle }} · {{ tierLabel(selectedNode.tier) }}</small>
            </div>
            <button type="button" class="close-btn" aria-label="关闭属性面板" @click="clearSelection">×</button>
          </div>

          <div class="insp-badges">
            <span class="health-badge" :class="selectedNode.health">{{ healthLabel(selectedNode) }}</span>
            <span class="tier-pill">{{ tierLabel(selectedNode.tier) }}</span>
          </div>

          <p v-if="selectedNode.description" class="insp-desc">{{ selectedNode.description }}</p>

          <div v-if="selectedNode.health === 'planned'" class="insp-callout neutral">
            该组件当前处于设计草稿态，尚未部署至线上运行快照；完成预检并发布后将切换为已部署活资源。
          </div>
          <div v-else-if="selectedNode.health === 'drift'" class="insp-callout warn">
            线上运行资源与当前方案草稿存在版本或字段偏离（Drift）；重新发布方案后将自动同步一致。
          </div>
          <div v-else-if="selectedNode.health === 'ai_unverified'" class="insp-callout warn">
            该节点由 AIP 生成，尚未经人工架构师核实确认，发布前必须完成核实或移除。
          </div>

          <div class="insp-actions">
            <button
              v-if="selectedNode.nav_target"
              type="button"
              class="btn-primary full"
              data-testid="arch-open-live-resource"
              @click="emit('navigateResource', selectedNode.nav_target)"
            >
              {{ selectedNode.nav_target.label }} ↗
            </button>

            <button
              v-if="canWrite && selectedNode.ai_draft && !selectedNode.verified"
              type="button"
              class="btn-primary full"
              data-testid="arch-verify-ai-node"
              :disabled="saving"
              @click="emit('verifyAiNode', selectedNode.id)"
            >
              确认人工核实该 AI 节点
            </button>

            <button
              v-if="canWrite && selectedNode.custom && selectedNode.tier === 'concept'"
              type="button"
              class="btn-ghost full"
              data-testid="arch-promote-concept"
              :disabled="saving"
              @click="emit('promoteConceptNode', selectedNode.id)"
            >
              升级为计划平台组件 (Component)
            </button>

            <button
              v-if="canWrite && selectedNode.custom"
              type="button"
              class="btn-danger full"
              data-testid="arch-delete-custom-node"
              :disabled="saving"
              @click="onDeleteCustomNode(selectedNode.id)"
            >
              移除自定义节点
            </button>
          </div>

          <div class="insp-connections">
            <h5>关联上下游链路 ({{ connectedEdges.length }})</h5>
            <ul v-if="connectedEdges.length">
              <li
                v-for="ce in connectedEdges"
                :key="ce.id"
                :class="{ invalid: !ce.valid && edgeValidityEnabled }"
                @click="selectEdge(ce)"
              >
                <span>{{ nodeName(ce.from_node_id) }} → {{ nodeName(ce.to_node_id) }}</span>
                <small>{{ !ce.valid ? `违规：${ce.invalid_reason}` : (ce.label || '合法依赖') }}</small>
              </li>
            </ul>
            <p v-else class="muted-note">暂无直接连线。</p>
          </div>
        </template>

        <template v-else-if="selectedEdge">
          <div class="insp-head">
            <div>
              <h4>架构依赖连线检查</h4>
              <small>{{ nodeName(selectedEdge.from_node_id) }} → {{ nodeName(selectedEdge.to_node_id) }}</small>
            </div>
            <button type="button" class="close-btn" aria-label="关闭连线面板" @click="clearSelection">×</button>
          </div>

          <div v-if="!selectedEdge.valid" class="insp-callout warn" data-testid="arch-edge-invalid-reason">
            <strong>违反平台架构语法（Edge Validity）：</strong>
            <p>{{ selectedEdge.invalid_reason }}</p>
          </div>
          <div v-else class="insp-callout ok">
            <strong>连线合法性校验通过：</strong>
            <p>符合 Cognitive「数据源 → 本体语义 → 逻辑/AI → 场景工作台 → 受控动作」分层治理边界。</p>
          </div>

          <button
            v-if="canWrite && selectedEdge.custom"
            type="button"
            class="btn-danger full"
            data-testid="arch-delete-custom-edge"
            :disabled="saving"
            @click="onDeleteCustomEdge(selectedEdge.id)"
          >
            移除此自定义连线
          </button>
        </template>
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useEventListener, useResizeObserver } from '@vueuse/core'
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import type {
  BlueprintCompiledSceneView,
  BlueprintView,
  OntologyDraft,
  SolutionArchEdgeDef,
  SolutionArchEdgeView,
  SolutionArchGraphView,
  SolutionArchNodeDef,
  SolutionArchNodeView,
  SolutionNodeCategory,
  SolutionNodeTier,
  SolutionResourceNavTarget,
} from '../api/ontologyDesign.api'

const props = defineProps<{
  blueprint: BlueprintView
  draft?: OntologyDraft
  canWrite: boolean
  saving: boolean
  highlightedNodeId?: string
  highlightedEdgeId?: string
}>()

const emit = defineEmits<{
  addArchNode: [node: SolutionArchNodeDef]
  deleteArchNode: [nodeId: string]
  verifyAiNode: [nodeId: string]
  promoteConceptNode: [nodeId: string]
  addArchEdge: [edge: SolutionArchEdgeDef]
  deleteArchEdge: [edgeId: string]
  navigateResource: [target: SolutionResourceNavTarget]
}>()

const emptyGraph: SolutionArchGraphView = {
  groups: [],
  nodes: [],
  edges: [],
  concept_count: 0,
  component_count: 0,
  live_resource_count: 0,
  drift_node_count: 0,
  invalid_edge_count: 0,
  unverified_ai_count: 0,
}

const graph = computed<SolutionArchGraphView>(() => props.blueprint.arch_graph ?? emptyGraph)
const primarySceneView = computed<BlueprintCompiledSceneView | undefined>(
  () => props.blueprint.compiled_scene_views?.[0],
)

const edgeValidityEnabled = ref(true)
const composerMode = ref<'' | 'node' | 'edge'>('')
const selectedNodeId = ref('')
const selectedEdgeId = ref('')

const nodeForm = reactive<{
  tier: SolutionNodeTier
  category: SolutionNodeCategory
  label: string
  description: string
  resourceRef: string
  aiDraft: boolean
}>({
  tier: 'concept',
  category: 'function_rule',
  label: '',
  description: '',
  resourceRef: '',
  aiDraft: false,
})

const edgeForm = reactive({
  fromNodeId: '',
  toNodeId: '',
  label: '',
  conceptual: false,
})

const bindableResources = computed(() => {
  const doc = props.draft
  if (!doc) return []
  switch (nodeForm.category) {
    case 'dataset':
      return (doc.available_datasets ?? []).map(d => ({ id: d.id, label: d.name || d.id }))
    case 'object':
      return doc.entities.map(e => ({ id: e.key, label: e.label || e.key }))
    case 'link':
      return doc.relations.map(r => ({ id: r.key, label: r.label || r.key }))
    case 'action':
      return doc.actions.map(a => ({ id: a.key, label: a.label || a.key }))
    case 'scene_view':
      return (props.blueprint.compiled_scene_views ?? []).map(sv => ({ id: sv.id, label: sv.name }))
    default:
      return []
  }
})

function onPickExistingResource() {
  const found = bindableResources.value.find(r => r.id === nodeForm.resourceRef)
  if (found && !nodeForm.label) {
    nodeForm.label = found.label
  }
}

function openNodeComposer(tier: SolutionNodeTier) {
  if (composerMode.value === 'node' && nodeForm.tier === tier) {
    composerMode.value = ''
    return
  }
  nodeForm.tier = tier
  nodeForm.category = tier === 'resource' ? 'object' : tier === 'component' ? 'scene_view' : 'function_rule'
  nodeForm.label = ''
  nodeForm.description = ''
  nodeForm.resourceRef = ''
  nodeForm.aiDraft = false
  composerMode.value = 'node'
}

function toggleEdgeComposer() {
  if (composerMode.value === 'edge') {
    composerMode.value = ''
    return
  }
  edgeForm.fromNodeId = graph.value.nodes[0]?.id ?? ''
  edgeForm.toNodeId = graph.value.nodes[1]?.id ?? ''
  edgeForm.label = ''
  edgeForm.conceptual = false
  composerMode.value = 'edge'
}

function submitNewNode() {
  if (!nodeForm.label.trim()) return
  const id = `arch_custom_${Date.now().toString(36)}`
  emit('addArchNode', {
    id,
    tier: nodeForm.tier,
    category: nodeForm.category,
    label: nodeForm.label.trim(),
    description: nodeForm.description.trim() || undefined,
    resource_ref: nodeForm.resourceRef || undefined,
    ai_draft: nodeForm.aiDraft || undefined,
    verified: nodeForm.aiDraft ? false : undefined,
  })
  composerMode.value = ''
  selectedNodeId.value = id
  selectedEdgeId.value = ''
}

function submitNewEdge() {
  if (!edgeForm.fromNodeId || !edgeForm.toNodeId || edgeForm.fromNodeId === edgeForm.toNodeId) return
  const id = `ae_custom_${Date.now().toString(36)}`
  emit('addArchEdge', {
    id,
    from_node_id: edgeForm.fromNodeId,
    to_node_id: edgeForm.toNodeId,
    label: edgeForm.label.trim() || undefined,
    conceptual: edgeForm.conceptual || undefined,
  })
  composerMode.value = ''
  selectedEdgeId.value = id
  selectedNodeId.value = ''
}

function onDeleteCustomNode(id: string) {
  clearSelection()
  emit('deleteArchNode', id)
}

function onDeleteCustomEdge(id: string) {
  clearSelection()
  emit('deleteArchEdge', id)
}

const selectedNode = computed(() => graph.value.nodes.find(n => n.id === selectedNodeId.value))
const selectedEdge = computed(() => graph.value.edges.find(e => e.id === selectedEdgeId.value))
const connectedEdges = computed(() =>
  graph.value.edges.filter(
    e => e.from_node_id === selectedNodeId.value || e.to_node_id === selectedNodeId.value,
  ),
)

function selectNode(node: SolutionArchNodeView) {
  selectedNodeId.value = node.id
  selectedEdgeId.value = ''
}

function selectEdge(edge: SolutionArchEdgeView) {
  selectedEdgeId.value = edge.id
  selectedNodeId.value = ''
}

function clearSelection() {
  selectedNodeId.value = ''
  selectedEdgeId.value = ''
}

function nodesByColumn(col: number) {
  return graph.value.nodes.filter(n => n.column === col)
}

function groupMeta(id: string) {
  const found = graph.value.groups.find(g => g.id === id)
  if (found) return found
  if (id === 'data_integration') return { name: '数据与原件接入层', description: '物理库表与作业凭证槽位' }
  if (id === 'ontology_logic') return { name: '本体语义与智能计算层', description: '业务对象、关系、规则与 AIP 智能体' }
  return { name: '场景工作台与动作闭环层', description: '可执行 SceneView、岗位角色与受控动作' }
}

function nodeName(id: string) {
  return graph.value.nodes.find(n => n.id === id)?.label ?? id
}

function tierLabel(tier: SolutionNodeTier) {
  if (tier === 'resource') return 'LIVE RESOURCE · 已绑定资源'
  if (tier === 'concept') return 'CONCEPT · 概念占位'
  return 'COMPONENT · 计划组件'
}

function healthLabel(node: SolutionArchNodeView) {
  if (node.health === 'ai_unverified') return 'AI 草稿 · 待核实'
  if (node.tier === 'concept') return '概念占位'
  switch (node.health) {
    case 'live':
      return '已部署 Live'
    case 'drift':
      return '线上偏离 Drift'
    case 'gap':
      return '待接源缺口'
    default:
      return '待发布组件'
  }
}

function categoryShort(cat: SolutionNodeCategory) {
  const map: Record<SolutionNodeCategory, string> = {
    dataset: 'DATASET',
    material: 'MATERIAL',
    object: 'OBJECT',
    link: 'LINK',
    function_rule: 'RULE/FX',
    agent: 'AGENT',
    scene_view: 'SCENEVIEW',
    action: 'ACTION',
    user_group: 'ROLE',
    external_system: 'EXT',
  }
  return map[cat] ?? cat.toUpperCase()
}

function categoryIconPath(cat: SolutionNodeCategory): string {
  switch (cat) {
    case 'dataset':
      return 'M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3Zm0 0v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3'
    case 'material':
      return 'M7 3h7l5 5v13H7V3Zm7 0v5h5M10 13h6M10 17h4'
    case 'object':
      return 'M12 2 3.5 6.8v10.4L12 22l8.5-4.8V6.8L12 2Zm0 20V11.6M3.5 6.8 12 11.6l8.5-4.8'
    case 'link':
      return 'M9.5 14.5 14.5 9.5M7 17a3.5 3.5 0 0 1 0-5l2-2a3.5 3.5 0 0 1 5 0M17 7a3.5 3.5 0 0 1 0 5l-2 2a3.5 3.5 0 0 1-5 0'
    case 'function_rule':
      return 'M14 4c-2.5-1.5-4.2 0-4.6 2.6L7 18c-.4 2.3-1.6 3-3.2 2.3M4.5 11h7M14.5 12.5l5.5 6.5m0-6.5-5.5 6.5'
    case 'agent':
      return 'M12 3v3M6 8h12a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2Zm3 5.5h.01M15 13.5h.01M9.5 16.5h5'
    case 'scene_view':
      return 'M3 4h18v16H3V4Zm0 5h18M9 9v11'
    case 'action':
      return 'M13.5 2.5 4.5 13.5h6.5l-1 8 9.5-11h-6.5l.5-8Z'
    case 'user_group':
      return 'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Zm-5.5 9a5.5 5.5 0 0 1 11 0M16 5a3 3 0 0 1 0 6m4 9a5 5 0 0 0-4-4.9'
    default:
      return 'M4 5h16v14H4V5Zm4 4h8m-8 4h5'
  }
}

// Dynamic SVG Curve Measurement
interface RenderedArchEdge {
  edge: SolutionArchEdgeView
  d: string
  midX: number
  midY: number
  pillText: string
}

const scrollArea = ref<HTMLElement>()
const boardEl = ref<HTMLElement>()
const svgBox = reactive({ width: 0, height: 0 })
const renderedArchEdges = shallowRef<RenderedArchEdge[]>([])

function measureArchEdges() {
  const board = boardEl.value
  if (!board) {
    renderedArchEdges.value = []
    return
  }
  const rect = board.getBoundingClientRect()
  if (rect.width < 40) return
  svgBox.width = board.scrollWidth
  svgBox.height = board.scrollHeight

  const nodeBox = (id: string) => {
    const el = board.querySelector<HTMLElement>(`[data-arch-node-id="${CSS.escape(id)}"]`)
    if (!el) return null
    const r = el.getBoundingClientRect()
    return {
      left: r.left - rect.left,
      right: r.right - rect.left,
      top: r.top - rect.top,
      bottom: r.bottom - rect.top,
      cx: r.left - rect.left + r.width / 2,
      cy: r.top - rect.top + r.height / 2,
    }
  }

  const out: RenderedArchEdge[] = []
  for (const edge of graph.value.edges) {
    const a = nodeBox(edge.from_node_id)
    const b = nodeBox(edge.to_node_id)
    if (!a || !b) continue

    let x1 = a.right
    let y1 = a.cy
    let x2 = b.left
    let y2 = b.cy

    if (Math.abs(a.cx - b.cx) < 40) {
      // Same column vertical connection
      x1 = a.right - 14
      x2 = b.right - 14
      const bendX = Math.max(a.right, b.right) + 22
      const d = `M ${x1} ${y1} C ${bendX} ${y1}, ${bendX} ${y2}, ${x2} ${y2}`
      out.push({
        edge,
        d,
        midX: bendX - 4,
        midY: (y1 + y2) / 2,
        pillText: !edge.valid && edgeValidityEnabled.value ? '违规连线' : (edge.label || '依赖'),
      })
      continue
    }

    if (a.cx > b.cx) {
      // Reverse right-to-left writeback (e.g. Action Col 5 -> Object Col 2, or Role Col 5 -> SceneView Col 4)
      const isAdjacentReverse = Math.abs(x1 - x2) < 340
      x1 = a.left
      x2 = b.right
      if (isAdjacentReverse) {
        const span = Math.max(24, Math.abs(x1 - x2) * 0.45)
        const d = `M ${x1} ${y1} C ${x1 - span} ${y1}, ${x2 + span} ${y2}, ${x2} ${y2}`
        out.push({
          edge,
          d,
          midX: (x1 + x2) / 2,
          midY: (y1 + y2) / 2 - 6,
          pillText: !edge.valid && edgeValidityEnabled.value ? '违规跨层直连' : (edge.label || '交互'),
        })
      } else {
        // Route multi-column writeback gently along lower corridor so gutters stay uncluttered
        const lowY = Math.max(y1, y2, rect.height - 22)
        const d = `M ${x1} ${y1 + 8} C ${x1 - 36} ${lowY}, ${x2 + 36} ${lowY}, ${x2} ${y2 + 8}`
        out.push({
          edge,
          d,
          midX: (x1 + x2) / 2,
          midY: lowY - 6,
          pillText: !edge.valid && edgeValidityEnabled.value ? '违规跨层直连' : (edge.label || '状态回写'),
        })
      }
      continue
    }

    const midX = (x1 + x2) / 2
    const span = Math.max(22, (x2 - x1) * 0.48)
    const d = `M ${x1} ${y1} C ${x1 + span} ${y1}, ${x2 - span} ${y2}, ${x2} ${y2}`
    out.push({
      edge,
      d,
      midX,
      midY: (y1 + y2) / 2 - 6,
      pillText: !edge.valid && edgeValidityEnabled.value ? '违规跨层直连' : (edge.label || '流转'),
    })
  }
  renderedArchEdges.value = out
}

let raf = 0
function scheduleMeasure() {
  if (raf) cancelAnimationFrame(raf)
  raf = requestAnimationFrame(() => {
    raf = 0
    measureArchEdges()
  })
}

useResizeObserver(boardEl, () => scheduleMeasure())
useEventListener(window, 'resize', () => scheduleMeasure())

watch(
  () => [props.blueprint, edgeValidityEnabled.value, selectedNodeId.value, selectedEdgeId.value],
  () => {
    void nextTick(() => scheduleMeasure())
  },
  { deep: true },
)

watch(
  () => props.highlightedNodeId,
  id => {
    if (id) {
      selectedNodeId.value = id
      selectedEdgeId.value = ''
    }
  },
)

watch(
  () => props.highlightedEdgeId,
  id => {
    if (id) {
      selectedEdgeId.value = id
      selectedNodeId.value = ''
    }
  },
)

onMounted(() => {
  void nextTick(() => scheduleMeasure())
})

onBeforeUnmount(() => {
  if (raf) cancelAnimationFrame(raf)
})
</script>

<style scoped>
.arch-workspace {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
  max-width: 100%;
}

.arch-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px 14px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
}

.arch-summary-strip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.stat-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-secondary);
}

.stat-chip .dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--emerald);
}

.stat-chip.live {
  background: var(--emerald-tint);
  color: var(--emerald);
  border-color: color-mix(in srgb, var(--emerald) 30%, transparent);
}

.stat-chip.drift,
.stat-chip.invalid,
.stat-chip.ai-warn {
  background: var(--amber-tint);
  color: var(--amber);
  border-color: var(--amber-border);
}

.arch-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.tool-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.tool-btn svg {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.tool-btn:hover {
  border-color: var(--brand);
  color: var(--brand-ink);
}

.tool-btn.active {
  background: var(--brand-tint);
  border-color: var(--brand);
  color: var(--brand-ink);
}

.tool-btn.launch {
  background: var(--brand-tint);
  border-color: color-mix(in srgb, var(--brand) 38%, transparent);
  color: var(--brand-ink);
}

.tool-btn.launch.live {
  background: var(--emerald-tint);
  border-color: color-mix(in srgb, var(--emerald) 40%, transparent);
  color: var(--emerald);
}

.validity-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-secondary);
  cursor: pointer;
}

.arch-composer {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 12px 14px;
  background: var(--bg-surface);
  border: 1px solid var(--brand);
  border-radius: 12px;
}

.composer-fields {
  display: flex;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 10px;
  flex: 1;
  min-width: 0;
}

.composer-fields label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12px;
  color: var(--ink-secondary);
}

.composer-fields label.grow {
  flex: 1 1 160px;
}

.composer-fields label.checkbox-inline {
  flex-direction: row;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 8px;
  font-weight: 600;
  color: var(--ink-primary);
}

.composer-fields input[type='text'],
.composer-fields select {
  height: 32px;
  padding: 0 9px;
  border-radius: 8px;
  border: 1px solid var(--line-strong);
  background: var(--bg-subtle);
  color: var(--ink-primary);
  font-size: 12.5px;
}

.composer-btns {
  display: flex;
  align-items: center;
  gap: 6px;
}

.arch-body {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  max-width: 100%;
}

.arch-scroll {
  flex: 1;
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
  padding: 16px;
}

.arch-board {
  position: relative;
  min-width: 960px;
  padding-bottom: 24px;
}

.arch-svg {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 2;
  overflow: hidden;
}

.arch-edge-group {
  pointer-events: stroke;
  cursor: pointer;
}

.arch-edge-group.dimmed {
  opacity: 0.16;
}

.edge-hit {
  fill: none;
  stroke: transparent;
  stroke-width: 14;
  pointer-events: stroke;
}

.edge-stroke {
  fill: none;
  stroke: var(--wire-flow);
  stroke-width: 1.55;
  opacity: 0.52;
  transition: opacity 0.16s ease, stroke-width 0.16s ease;
}

.edge-stroke.proposal {
  stroke: var(--teal);
  stroke-dasharray: 4 3;
  opacity: 0.68;
}

.edge-stroke.conceptual {
  stroke-dasharray: 3 4;
  opacity: 0.5;
}

.edge-stroke.invalid {
  stroke: var(--amber-border);
  stroke-width: 2.4;
  stroke-dasharray: 6 4;
  opacity: 1;
}

.arch-edge-group:hover .edge-stroke,
.arch-edge-group.selected .edge-stroke {
  stroke-width: 2.5;
  opacity: 1;
}

.edge-pill-bg {
  fill: var(--bg-surface);
  stroke: var(--line-strong);
  stroke-width: 1;
  pointer-events: all;
}

.edge-pill-bg.invalid {
  fill: var(--amber-tint);
  stroke: var(--amber-border);
}

.edge-pill-text {
  font-size: 11px;
  font-weight: 600;
  fill: var(--ink-secondary);
  pointer-events: none;
}

.edge-pill-text.invalid {
  fill: var(--amber);
}

/* Do NOT set z-index on .arch-groups-grid or .arch-group-box so node cards (z-index: 4) sit cleanly above .arch-svg (z-index: 2) while group backdrops stay beneath! */
.arch-groups-grid {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 2.15fr) minmax(0, 2.15fr);
  gap: 20px;
  align-items: stretch;
}

.arch-group-box {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 12px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
}

.arch-group-box.group-ontology {
  background: color-mix(in srgb, var(--brand-tint) 38%, var(--bg-subtle));
}

.arch-group-box.group-operations {
  background: color-mix(in srgb, var(--teal-tint) 34%, var(--bg-subtle));
}

.group-head {
  position: relative;
  z-index: 4;
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--line-border);
}

.group-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.group-head h3 {
  margin: 0;
  font-size: 13.5px;
  font-weight: 700;
  color: var(--ink-primary);
}

.group-count {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--ink-muted);
}

.group-head p {
  margin: 0;
  font-size: 11.5px;
  color: var(--ink-muted);
}

.group-columns {
  display: grid;
  gap: 18px;
  align-items: start;
  min-width: 0;
}

.group-columns.single {
  grid-template-columns: minmax(0, 1fr);
}

.group-columns.dual {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.arch-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.col-caption {
  position: relative;
  z-index: 4;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--ink-secondary);
  padding: 0 2px;
}

.arch-node-card {
  position: relative;
  z-index: 4;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 11px;
  border-radius: 12px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease;
}

.arch-node-card.tier-concept {
  border-style: dashed;
  border-color: var(--line-strong);
  background: color-mix(in srgb, var(--bg-surface) 84%, var(--bg-subtle));
}

.arch-node-card.health-gap,
.arch-node-card.health-drift,
.arch-node-card.health-ai_unverified {
  border-color: var(--amber-border);
}

.arch-node-card.is-workbench {
  border-color: color-mix(in srgb, var(--brand) 48%, var(--line-border));
}

.arch-node-card:hover,
.arch-node-card.selected,
.arch-node-card.highlighted {
  border-color: var(--brand);
}

.arch-node-card.selected {
  background: color-mix(in srgb, var(--brand-tint) 32%, var(--bg-surface));
}

.node-top {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.cat-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: var(--brand-tint);
  color: var(--brand-ink);
  flex-shrink: 0;
}

.cat-icon.agent,
.cat-icon.scene_view {
  background: var(--teal-tint);
  color: var(--teal);
}

.cat-icon.user_group {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.cat-icon svg {
  width: 13.5px;
  height: 13.5px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.65;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.node-subtitle {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10.5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--ink-muted);
}

.health-badge {
  padding: 1.5px 7px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
  white-space: nowrap;
  background: var(--bg-subtle);
  color: var(--ink-secondary);
  border: 1px solid var(--line-border);
}

.health-badge.live {
  background: var(--emerald-tint);
  color: var(--emerald);
  border-color: color-mix(in srgb, var(--emerald) 35%, transparent);
}

.health-badge.gap,
.health-badge.drift,
.health-badge.ai_unverified {
  background: var(--amber-tint);
  color: var(--amber);
  border-color: var(--amber-border);
}

.node-title {
  font-size: 13px;
  font-weight: 700;
  color: var(--ink-primary);
  line-height: 1.35;
}

.node-desc {
  margin: 0;
  font-size: 11.5px;
  color: var(--ink-secondary);
  line-height: 1.45;
}

.node-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.node-metrics span {
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 10.5px;
  color: var(--ink-muted);
}

.workbench-inline-btn {
  margin-top: 2px;
  padding: 5px 9px;
  border-radius: 8px;
  border: 1px solid color-mix(in srgb, var(--brand) 38%, transparent);
  background: var(--brand-tint);
  color: var(--brand-ink);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  text-align: center;
}

.arch-inspector {
  width: 310px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  border-radius: 12px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
}

.insp-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.insp-head h4 {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  color: var(--ink-primary);
}

.insp-head small {
  display: block;
  margin-top: 2px;
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--ink-muted);
}

.close-btn {
  width: 26px;
  height: 26px;
  border-radius: 6px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-secondary);
  cursor: pointer;
}

.insp-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.tier-pill {
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--line-border);
  font-size: 10.5px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--ink-muted);
}

.insp-desc {
  margin: 0;
  font-size: 12.5px;
  color: var(--ink-secondary);
}

.insp-callout {
  padding: 9px 10px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  font-size: 12px;
  color: var(--ink-secondary);
}

.insp-callout p {
  margin: 4px 0 0;
}

.insp-callout.warn {
  background: var(--amber-tint);
  border-color: var(--amber-border);
  color: var(--amber);
}

.insp-callout.ok {
  background: var(--emerald-tint);
  border-color: color-mix(in srgb, var(--emerald) 40%, transparent);
  color: var(--emerald);
}

.insp-actions {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.btn-primary,
.btn-ghost,
.btn-danger {
  height: 32px;
  padding: 0 12px;
  border-radius: 8px;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}

.btn-primary {
  border: 1px solid var(--brand);
  background: var(--brand);
  color: #ffffff;
}

.btn-ghost {
  border: 1px solid var(--line-strong);
  background: var(--bg-surface);
  color: var(--ink-primary);
}

.btn-danger {
  border: 1px solid color-mix(in srgb, var(--crimson) 42%, transparent);
  background: var(--crimson-tint);
  color: var(--crimson);
}

.full {
  width: 100%;
}

.insp-connections h5 {
  margin: 4px 0 6px;
  font-size: 12px;
  color: var(--ink-primary);
}

.insp-connections ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.insp-connections li {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 7px 9px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  cursor: pointer;
  font-size: 12px;
}

.insp-connections li.invalid {
  border-color: var(--amber-border);
  background: var(--amber-tint);
  color: var(--amber);
}

.insp-connections li small {
  font-size: 11px;
  color: var(--ink-muted);
}

.insp-connections li.invalid small {
  color: var(--amber);
}

.muted-note {
  margin: 0;
  font-size: 12px;
  color: var(--ink-muted);
}

@media (max-width: 960px) {
  .arch-body {
    flex-direction: column;
  }

  .arch-inspector {
    width: 100%;
  }
}
</style>
