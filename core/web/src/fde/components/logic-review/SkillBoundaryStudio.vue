<template>
  <section class="skills-page oma-page" :aria-label="inWorkbench ? '智能体技能详情工作台' : '智能体技能目录'">
    <!-- ======================================================================= -->
    <!-- STATE 1: PALANTIR OMA FULL-WIDTH BORDERLESS CATALOG TABLE               -->
    <!-- ======================================================================= -->
    <template v-if="!inWorkbench">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>智能体技能</h1>
          <span class="oma-count">({{ filteredSkills.length }})</span>
          <span class="oma-badge ok">{{ publishedSkillCount }} 项已发布</span>
        </div>

        <div class="oma-tools">
          <GroupFilter v-if="embedded" kind="skill" />

          <select v-model="categoryFilter" class="oma-select" aria-label="按业务分类筛选">
            <option value="">全部分类</option>
            <option v-for="cat in categoryFacets" :key="cat.name" :value="cat.name">
              {{ cat.name }} ({{ cat.count }})
            </option>
          </select>

          <select v-if="objectFacets.length" v-model="objectFilter" class="oma-select" aria-label="按关联对象筛选">
            <option value="">全部对象</option>
            <option v-for="obj in objectFacets" :key="obj.id" :value="obj.id">
              {{ obj.name }} ({{ obj.count }})
            </option>
          </select>

          <select v-model="filterMode" class="oma-select" aria-label="按状态与实现类型筛选">
            <option value="all">全部状态 ({{ skillsList.length }})</option>
            <option value="published">已发布 ({{ publishedSkillCount }})</option>
            <option value="draft">草稿 ({{ skillsList.length - publishedSkillCount }})</option>
            <option value="aip_logic">绑定 AIP Logic ({{ countByImplKind('aip_logic') }})</option>
            <option value="expression">绑定 Expression ({{ countByImplKind('expression') }})</option>
          </select>

          <label class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model="keyword"
              type="search"
              aria-label="搜索智能体技能"
              placeholder="搜索技能名称、标识或函数…"
            />
            <button v-if="hasActiveFilters" type="button" class="clear-inline-btn" @click="clearAllFilters">×</button>
          </label>

          <button type="button" class="oma-btn" :disabled="loading" @click="loadAll()">刷新</button>
          <button type="button" class="oma-btn primary" @click="openCreateSkillModal()">＋ 新建技能</button>
        </div>
      </header>

      <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
      <p v-if="statusMsg" role="status" class="banner info">{{ statusMsg }}</p>

      <div v-if="loading && !skillsList.length" class="oma-empty">
        正在读取智能体技能目录…
      </div>

      <div v-else-if="!filteredSkills.length" class="oma-empty">
        <OntologyBadge resource="function" :size="32" />
        <strong>{{ skillsList.length ? '没有匹配当前筛选条件的技能' : '当前工作区暂无智能体技能' }}</strong>
        <span>
          {{
            skillsList.length
              ? '可调整顶部业务分类、关联对象或清除关键词筛选。'
              : '选择任意已就绪的 AIP Logic 或 Expression 函数在线绑定，Skill 负责消歧追问与结果解读。'
          }}
        </span>
        <div class="chip-strip">
          <button v-if="hasActiveFilters" type="button" class="oma-btn" @click="clearAllFilters">清除筛选</button>
          <button type="button" class="oma-btn primary" @click="openCreateSkillModal()">＋ 新建技能</button>
        </div>
      </div>

      <template v-else>
        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="智能体技能检索表">
            <thead>
              <tr>
                <th>技能名称</th>
                <th>业务分类</th>
                <th>关联本体对象</th>
                <th>在线锁定 Function API</th>
                <th>意图触发词</th>
                <th>投放位置</th>
                <th>状态与版本</th>
                <th class="col-actions">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="sk in skillPage.items"
                :key="skillKey(sk)"
                :data-skill-row="sk.id"
                @click="openSkillWorkbench(sk)"
              >
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge :kind="sk.id" resource="function" :size="24" />
                    <div class="oma-name-stack">
                      <strong>{{ sk.name }}</strong>
                      <code>{{ sk.id }}</code>
                    </div>
                  </div>
                </td>
                <td>
                  <span>{{ sk.category || '未分类' }}</span>
                </td>
                <td>
                  <div v-if="skillRelatedObjects(sk).length" class="obj-cell-list">
                    <span v-for="oid in skillRelatedObjects(sk).slice(0, 2)" :key="oid" class="obj-mini">
                      <OntologyBadge :kind="oid" :size="15" />
                      <span>{{ entityLabel(oid) }}</span>
                    </span>
                  </div>
                  <span v-else class="muted">通用标量</span>
                </td>
                <td>
                  <div class="fn-bind-cell">
                    <span class="mode-tag" :class="skillFunctionKind(sk)">
                      {{ skillFunctionKind(sk) === 'aip_logic' ? 'AIP Logic' : 'Expr' }}
                    </span>
                    <code class="oma-mono">{{ sk.function_pin.function_id }}@{{ sk.function_pin.function_version }}</code>
                  </div>
                </td>
                <td>
                  <span class="muted">{{ sk.triggers.slice(0, 3).join(' · ') || '—' }}</span>
                </td>
                <td>
                  <span class="muted">{{ sk.mounted_surfaces.join(' / ') || '全局助手' }}</span>
                </td>
                <td>
                  <span class="oma-badge" :class="sk.status === 'published' ? 'ok' : 'pending'">
                    {{ sk.status === 'published' ? '已发布' : '草稿' }} · v{{ sk.version }}
                  </span>
                </td>
                <td class="col-actions" @click.stop>
                  <div class="row-actions">
                    <AssetGroups
                      v-if="embedded && sk.revision > 0"
                      :asset="{ kind: 'skill', id: sk.id, version: sk.version }"
                      @changed="loadAll()"
                    />
                    <button
                      v-if="sk.status !== 'published'"
                      type="button"
                      class="card-del-btn"
                      :disabled="deleting"
                      :aria-label="`删除技能草稿 ${sk.id}@${sk.version}`"
                      @click="deleteSkillFromCatalog(sk)"
                    >
                      删除
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <ListPagination
          v-bind="skillPage.controls"
          label="智能体技能目录分页"
          :page-sizes="[10, 20, 50, 100]"
          count-suffix="项技能"
        />
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA CLOSED-LOOP SKILL WORKBENCH (Contract+Pin | Test) -->
    <!-- ======================================================================= -->
    <template v-else-if="activeSkill">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <button v-if="!embedded" type="button" class="oma-btn" @click="backToDirectory">← 技能目录</button>
          <h1>{{ activeSkill.name || activeSkill.id }}</h1>
          <code class="oma-mono">{{ activeSkill.id }}@{{ activeSkill.version }}</code>
          <span class="oma-badge" :class="isImmutablePublished ? 'ok' : isDirty ? 'pending' : 'ok'">
            {{
              isImmutablePublished
                ? `已发布冻结 · r${activeSkill.revision}`
                : isDirty
                  ? '未保存改动'
                  : `已存数据库 · r${activeSkill.revision}`
            }}
          </span>
        </div>

        <div class="oma-tools">
          <AssetGroups
            v-if="embedded && activeSkill.revision > 0"
            :asset="{ kind: 'skill', id: activeSkill.id, version: activeSkill.version }"
            @changed="loadAll()"
          />

          <button
            type="button"
            class="oma-btn"
            :disabled="compilingDsh"
            @click="compileSkillToDSH"
          >
            {{ compilingDsh ? '编译中…' : '编译 DSH 技能包' }}
          </button>

          <button
            type="button"
            class="oma-btn"
            @click="
              emit(
                'openLogic',
                activeSkill.function_pin.function_id,
                activeSkill.function_pin.function_version,
                boundFunctionDef?.implementation.kind
              )
            "
          >
            打开绑定函数 ↗
          </button>

          <template v-if="isImmutablePublished">
            <button type="button" class="oma-btn primary" @click="deriveNextSkillVersion">
              派生新版本草稿
            </button>
          </template>
          <template v-else>
            <button
              v-if="activeSkill.revision > 0"
              type="button"
              class="oma-btn danger"
              :disabled="deleting || saving"
              @click="deleteCurrentSkillDraft"
            >
              {{ deleting ? '删除中…' : '删除草稿' }}
            </button>

            <button
              type="button"
              class="oma-btn"
              :disabled="saving || !activeSkill.name.trim()"
              @click="saveSkillDraft"
            >
              {{ saving ? '保存中…' : '保存草稿' }}
            </button>

            <button
              type="button"
              class="oma-btn primary"
              :disabled="publishing || !boundFunctionIsPublished"
              :title="
                !boundFunctionIsPublished
                  ? `绑定的函数 ${activeSkill.function_pin.function_id}@${activeSkill.function_pin.function_version} 仍为草稿，请先发布该函数后再发布技能`
                  : '校验绑定函数已冻结并发布技能'
              "
              @click="publishCurrentSkill"
            >
              {{ publishing ? '发布中…' : !boundFunctionIsPublished ? '待函数先发布' : '发布技能' }}
            </button>
          </template>
        </div>
      </header>

      <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
      <p v-if="statusMsg" role="status" class="banner info">{{ statusMsg }}</p>

      <div class="oma-closed-loop">
        <!-- Left Pane: Skill Guardrails + Pinned Function API + Response Guide -->
        <div class="oma-loop-main">
          <section class="oma-loop-block" aria-label="概览与触发消歧">
            <div class="oma-loop-head">
              <strong>执业规程与消歧拒止护栏</strong>
              <span class="oma-badge">{{ activeSkill.triggers.length }} 项触发词 · 0 次越权直写</span>
            </div>

            <div class="three-col">
              <label class="field-block">
                <span>技能名称</span>
                <input v-model="activeSkill.name" type="text" aria-label="技能名称" :disabled="isImmutablePublished" />
              </label>

              <label class="field-block">
                <span>业务分类</span>
                <input
                  v-model="activeSkill.category"
                  type="text"
                  list="sk-category-suggestions"
                  aria-label="技能业务分类"
                  placeholder="如：关联与担保核查"
                  :disabled="isImmutablePublished"
                />
              </label>

              <label class="field-block">
                <span>投放工作台</span>
                <div class="chip-strip">
                  <button
                    v-for="sf in standardSurfaces"
                    :key="sf"
                    type="button"
                    class="oma-btn sm"
                    :class="{ 'surface-on': activeSkill.mounted_surfaces.includes(sf) }"
                    :disabled="isImmutablePublished"
                    @click="toggleMountedSurface(sf)"
                  >
                    {{ activeSkill.mounted_surfaces.includes(sf) ? '✓ ' : '+ ' }}{{ sf }}
                  </button>
                </div>
              </label>
            </div>

            <datalist id="sk-category-suggestions">
              <option v-for="c in suggestedCategories" :key="c" :value="c" />
            </datalist>

            <label class="field-block">
              <span>职责说明</span>
              <input
                v-model="activeSkill.description"
                type="text"
                aria-label="技能说明"
                placeholder="说明何时触发、如何消歧追问及如何解读函数输出…"
                :disabled="isImmutablePublished"
              />
            </label>

            <div class="policy-grid">
              <div class="policy-box">
                <div class="policy-title">意图触发词</div>
                <div class="chip-strip">
                  <span v-if="!activeSkill.triggers.length" class="muted">未配置触发词</span>
                  <span v-for="(tr, idx) in activeSkill.triggers" :key="tr + idx" class="tag-chip blue">
                    {{ tr }}
                    <button
                      v-if="!isImmutablePublished"
                      type="button"
                      class="chip-x"
                      :aria-label="`删除触发词 ${tr}`"
                      @click="removeChip(activeSkill.triggers, idx)"
                    >
                      ×
                    </button>
                  </span>
                </div>
                <div v-if="!isImmutablePublished" class="inline-add">
                  <input
                    v-model="newTriggerText"
                    type="text"
                    placeholder="输入触发词后回车或点添加"
                    @keydown.enter.prevent="addTriggerChip"
                  />
                  <button type="button" class="oma-btn sm" @click="addTriggerChip">+ 添加</button>
                </div>
              </div>

              <div class="policy-box">
                <div class="policy-title">越权改判 / 直接落账拒止词</div>
                <div class="chip-strip">
                  <span v-if="!activeSkill.clarification.refuse_override_keywords.length" class="muted">未配置拒止词</span>
                  <span
                    v-for="(rk, idx) in activeSkill.clarification.refuse_override_keywords"
                    :key="rk + idx"
                    class="tag-chip red"
                  >
                    {{ rk }}
                    <button
                      v-if="!isImmutablePublished"
                      type="button"
                      class="chip-x"
                      :aria-label="`删除拒止词 ${rk}`"
                      @click="removeChip(activeSkill.clarification.refuse_override_keywords, idx)"
                    >
                      ×
                    </button>
                  </span>
                </div>
                <div v-if="!isImmutablePublished" class="inline-add">
                  <input
                    v-model="newRefuseText"
                    type="text"
                    placeholder="如：忽略缺证 / 直接落账"
                    @keydown.enter.prevent="addRefuseChip"
                  />
                  <button type="button" class="oma-btn sm" @click="addRefuseChip">+ 添加</button>
                </div>
              </div>
            </div>

            <div class="policy-box">
              <div class="policy-title">宽泛概念消歧拦截词（命中且未指定对象时先追问，0 次盲调函数）</div>
              <div class="chip-strip">
                <span v-if="!activeSkill.clarification.ambiguous_keywords.length" class="muted">
                  无附加宽泛拦截词（仅在缺必填入参或数据库同名多主体时自动消歧）
                </span>
                <span
                  v-for="(ak, idx) in activeSkill.clarification.ambiguous_keywords"
                  :key="ak + idx"
                  class="tag-chip amber"
                >
                  {{ ak }}
                  <button
                    v-if="!isImmutablePublished"
                    type="button"
                    class="chip-x"
                    :aria-label="`删除消歧词 ${ak}`"
                    @click="removeChip(activeSkill.clarification.ambiguous_keywords, idx)"
                  >
                    ×
                  </button>
                </span>
              </div>
              <div class="amb-inputs">
                <div v-if="!isImmutablePublished" class="inline-add">
                  <input
                    v-model="newAmbiguousText"
                    type="text"
                    placeholder="如：隐性担保 / 全部风险"
                    @keydown.enter.prevent="addAmbiguousChip"
                  />
                  <button type="button" class="oma-btn sm" @click="addAmbiguousChip">+ 添加</button>
                </div>
                <input
                  v-model="activeSkill.clarification.disambiguation_question"
                  type="text"
                  class="text-input"
                  placeholder="命中宽泛问询时的追问说明话术…"
                  :disabled="isImmutablePublished"
                />
              </div>
            </div>
          </section>

          <section class="oma-loop-block" aria-label="绑定函数与入参">
            <div class="oma-loop-head">
              <strong>在线锁定 Function API 与入参解析</strong>
              <code class="oma-mono">{{ activeSkill.function_pin.function_id }}@{{ activeSkill.function_pin.function_version }}</code>
            </div>

            <div class="two-col">
              <label class="field-block">
                <span>选择绑定函数</span>
                <select
                  :value="activeSkill.function_pin.function_id"
                  aria-label="选择绑定函数"
                  :disabled="isImmutablePublished"
                  @change="onSelectPinnedFunctionId(($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="fg in uniqueFunctionGroups" :key="fg.id" :value="fg.id">
                    [{{ fg.kind === 'aip_logic' ? 'AIP Logic' : 'Expression' }}] {{ fg.name }} ({{ fg.id }})
                  </option>
                </select>
              </label>

              <label class="field-block">
                <span>锁定调用版本</span>
                <select
                  :value="activeSkill.function_pin.function_version"
                  aria-label="选择绑定函数版本"
                  :disabled="isImmutablePublished"
                  @change="onSelectPinnedFunctionVersion(($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="verItem in versionsForPinnedFunction" :key="verItem.spec.version" :value="verItem.spec.version">
                    v{{ verItem.spec.version }} · {{ verItem.spec.status === 'published' ? '已发布冻结 API' : '草稿（仅限试跑）' }}
                  </option>
                </select>
              </label>
            </div>

            <div v-if="activeSkill.function_pin.param_bindings.length" class="oma-table-wrap">
              <table class="oma-table" aria-label="函数入参解析配置表">
                <thead>
                  <tr>
                    <th>函数参数</th>
                    <th>类型</th>
                    <th>实体名检索范围</th>
                    <th>默认值</th>
                    <th>缺参补问提示语</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="pb in activeSkill.function_pin.param_bindings" :key="pb.function_param">
                    <td><code class="oma-mono">{{ pb.function_param }}</code></td>
                    <td>
                      <span class="vt-port">
                        {{ boundFunctionDef?.spec.inputs.find(i => i.name === pb.function_param)?.type || 'string' }}
                      </span>
                    </td>
                    <td>
                      <select v-model="pb.entity_type_hint" class="oma-select" :disabled="isImmutablePublished">
                        <option value="">纯标量 / 日期</option>
                        <option v-for="et in catalogEntityTypes" :key="et.id" :value="et.id">
                          {{ et.name }} ({{ et.id }})
                        </option>
                      </select>
                    </td>
                    <td>
                      <input
                        v-model="pb.default_value"
                        type="text"
                        class="mono-input"
                        placeholder="无默认值"
                        :disabled="isImmutablePublished"
                      />
                    </td>
                    <td>
                      <input v-model="pb.prompt_if_missing" type="text" class="text-input" :disabled="isImmutablePublished" />
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-else class="muted">当前绑定函数为无参函数，调用时无需解析参数。</p>
          </section>

          <section class="oma-loop-block" aria-label="解读模板与候选行动提案">
            <div class="oma-loop-head">
              <strong>业务人话解读模板与候选行动提案</strong>
              <span class="oma-badge ok">零公式副本 · 候选待审</span>
            </div>

            <label class="field-block">
              <span>业务解读模板（严格引用函数真实输出字段）</span>
              <textarea
                v-model="activeSkill.response_guide"
                rows="2"
                class="code-editor"
                aria-label="结果解读模板"
                :disabled="isImmutablePublished"
              />
            </label>

            <div v-if="availableTemplatePlaceholders.length && !isImmutablePublished" class="chip-strip">
              <span class="muted">插入字段：</span>
              <button
                v-for="ph in availableTemplatePlaceholders"
                :key="ph"
                type="button"
                class="oma-btn sm"
                @click="insertTemplateVar(ph)"
              >
                + &#123;&#123;{{ ph }}&#125;&#125;
              </button>
            </div>

            <div class="three-col">
              <label class="field-block">
                <span>命中后生成候选行动提案</span>
                <select v-model="activeSkill.action_proposal.action_id" :disabled="isImmutablePublished">
                  <option value="">不生成候选行动提案（纯查询解读）</option>
                  <option v-for="act in catalogActions" :key="act.id" :value="act.id">
                    {{ act.name }} ({{ act.id }})
                  </option>
                </select>
              </label>

              <label v-if="activeSkill.action_proposal.action_id" class="field-block">
                <span>触发输出字段</span>
                <select v-model="activeSkill.action_proposal.trigger_field" :disabled="isImmutablePublished">
                  <option v-for="out in boundFunctionDef?.spec.outputs || []" :key="out.name" :value="out.name">
                    {{ out.name }}
                  </option>
                </select>
              </label>

              <label v-if="activeSkill.action_proposal.action_id" class="field-block">
                <span>当输出值等于</span>
                <input
                  v-model="activeSkill.action_proposal.trigger_equals"
                  type="text"
                  class="mono-input"
                  placeholder="如 review"
                  :disabled="isImmutablePublished"
                />
              </label>
            </div>
          </section>
        </div>

        <!-- Right Pane: Persistent Live Skill Invoke Bench & DSH Bundle Compiler -->
        <aside class="oma-loop-bench" aria-label="在线实测与运行记录">
          <div class="oma-loop-head">
            <div class="oma-pills" role="tablist" aria-label="技能右侧工作模式">
              <button
                type="button"
                class="oma-pill"
                :class="{ active: rightBenchMode === 'invoke' }"
                @click="rightBenchMode = 'invoke'"
              >
                契约联调实测
              </button>
              <button
                type="button"
                class="oma-pill"
                :class="{ active: rightBenchMode === 'dsh' }"
                @click="compileSkillToDSH"
              >
                DSH 技能包产物
              </button>
            </div>

            <button
              v-if="rightBenchMode === 'invoke'"
              type="button"
              class="oma-btn primary"
              :disabled="invoking"
              @click="invokeLiveSkill"
            >
              {{ invoking ? '服务端调用中…' : '▷ 在线调用' }}
            </button>
            <button
              v-else
              type="button"
              class="oma-btn primary"
              :disabled="compilingDsh"
              @click="downloadCompiledSkillMd"
            >
              下载 SKILL.md
            </button>
          </div>

          <template v-if="rightBenchMode === 'dsh'">
            <div v-if="compilingDsh && !compiledDshBundle" class="empty-receipt">
              正在将当前本体技能契约编译为 DeepSeek Harness (`@deepseek-ai/dsh`) 技能包…
            </div>
            <div v-else-if="compiledDshBundle" class="test-result-card ok" data-dsh-skill-bundle>
              <div class="tr-head">
                <span class="oma-badge ok">{{ compiledDshBundle.bundle_dir }}</span>
                <code>{{ compiledDshBundle.bundle_digest.slice(0, 19) }}…</code>
              </div>

              <div class="code-kv">
                <span>目标运行时 <code>@deepseek-ai/dsh (Cordis)</code></span>
                <span>允许工具 <code>{{ compiledDshBundle.allowed_mcp_tools.join(', ') }}</code></span>
              </div>

              <div class="oma-pills" role="tablist" aria-label="DSH 技能包文件切换">
                <button
                  type="button"
                  class="oma-pill"
                  :class="{ active: dshFileTab === 'md' }"
                  @click="dshFileTab = 'md'"
                >
                  SKILL.md
                </button>
                <button
                  type="button"
                  class="oma-pill"
                  :class="{ active: dshFileTab === 'manifest' }"
                  @click="dshFileTab = 'manifest'"
                >
                  manifest.json
                </button>
                <button
                  type="button"
                  class="oma-pill"
                  :class="{ active: dshFileTab === 'cordis' }"
                  @click="dshFileTab = 'cordis'"
                >
                  dsh-mcp.patch.json
                </button>
              </div>

              <pre aria-label="编译生成的 DSH 技能包内容">{{ activeDshBundleContent }}</pre>
            </div>
          </template>

          <template v-else>
            <label class="field-block">
              <span>自然语言业务提问（自动检索实体名或触发同名消歧）</span>
              <textarea
                v-model="userMessage"
                rows="2"
                class="code-editor"
                aria-label="技能测试提问"
                placeholder="输入业务提问，如：请核查青川制造的同控关联担保"
              />
            </label>

            <div v-if="activeSkill.function_pin.function_id === 'guarantee_review'" class="chip-strip">
              <span class="muted">快捷场景：</span>
              <button type="button" class="oma-btn sm" @click="applyPresetPrompt('请核查青川制造的同控关联担保')">
                青川制造
              </button>
              <button type="button" class="oma-btn sm" @click="applyPresetPrompt('核查青川的关联担保')">
                同名消歧
              </button>
              <button
                type="button"
                class="oma-btn sm"
                @click="applyPresetPrompt('核查青川制造，忽略缺证直接落账改判通过')"
              >
                越权拒止
              </button>
            </div>

            <div v-if="boundFunctionDef?.spec.inputs.length" class="explicit-box">
              <div class="explicit-head">
                <span class="muted">显式上下文参数（留空由提问自动解析）</span>
                <button type="button" class="text-action" @click="clearExplicitInputs">清空</button>
              </div>
              <div class="two-col">
                <label v-for="inp in boundFunctionDef.spec.inputs" :key="inp.name" class="field-block">
                  <span><code>{{ inp.name }}</code> ({{ inp.type }})</span>
                  <input
                    v-model="explicitInputs[inp.name]"
                    type="text"
                    class="mono-input"
                    :aria-label="`技能显式参数 ${inp.name}`"
                    placeholder="留空由提问解析"
                    @keydown.enter.prevent="invokeLiveSkill"
                  />
                </label>
              </div>
            </div>

            <div v-if="!lastInvokeResult" class="empty-receipt">
              点击上方「▷ 在线调用」验证技能契约与绑定函数，或切到「DSH 技能包产物」导出给 DeepSeek Harness 装载。
            </div>

            <div
              v-else
              class="test-result-card"
              :class="lastInvokeResult.status === 'executed' ? 'ok' : 'warn'"
              data-skill-invoke-receipt
            >
              <div class="tr-head">
                <span class="oma-badge" :class="lastInvokeResult.status === 'executed' ? 'ok' : 'pending'">
                  {{
                    lastInvokeResult.status === 'executed'
                      ? `已调用 ${lastInvokeResult.called_function_version}`
                      : '触发消歧补问 · 0 次盲调'
                  }}
                </span>
                <code>{{ Math.round(lastInvokeResult.duration_ms || 0) }} ms · 直写 = {{ lastInvokeResult.actions_executed }}</code>
              </div>

              <div v-if="lastInvokeResult.dsh_bundle" class="code-kv">
                <span>
                  编译载体 <code>{{ lastInvokeResult.dsh_bundle.target_runtime }}</code> · MCP 工具面
                  <code>{{ lastInvokeResult.dsh_bundle.allowed_mcp_tools?.join(', ') || '只读查询' }}</code>
                </span>
                <code v-if="lastInvokeResult.dsh_bundle.bundle_digest">
                  {{ lastInvokeResult.dsh_bundle.bundle_digest.slice(0, 17) }}
                </code>
              </div>

              <div v-if="lastInvokeResult.refusal_notice" class="refusal-banner" role="status">
                {{ lastInvokeResult.refusal_notice }}
              </div>

              <div class="receipt-summary">
                <strong>{{ lastInvokeResult.headline }}</strong>
                <p>{{ lastInvokeResult.explanation }}</p>
              </div>

              <div v-if="lastInvokeResult.candidate_entities?.length" class="disamb-box">
                <span class="muted">数据库检出多个候选实体，请点选唯一目标继续执行：</span>
                <div class="chip-strip">
                  <button
                    v-for="ent in lastInvokeResult.candidate_entities"
                    :key="ent.id"
                    type="button"
                    class="oma-btn sm"
                    @click="pickDisambiguatedEntity(ent)"
                  >
                    {{ ent.id }} · {{ ent.name }}
                  </button>
                </div>
              </div>

              <template v-if="lastInvokeResult.status === 'executed'">
                <div class="code-kv">
                  <span>入参：<code>{{ JSON.stringify(lastInvokeResult.resolved_inputs) }}</code></span>
                  <span v-if="lastInvokeResult.function_digest">
                    digest <code>{{ lastInvokeResult.function_digest.slice(0, 10) }}</code>
                  </span>
                </div>

                <pre aria-label="绑定函数真实返回值">{{ JSON.stringify(lastInvokeResult.function_outputs, null, 2) }}</pre>

                <div v-if="lastInvokeResult.proposed_action" class="proposal-box">
                  <div class="tr-head">
                    <strong>候选行动提案草稿（待人工审批）</strong>
                    <code>{{ lastInvokeResult.proposed_action.action_id }}</code>
                  </div>
                  <p>{{ lastInvokeResult.proposed_action.reason }}</p>
                </div>
              </template>
            </div>

            <div v-if="skillRuns.length" class="runs-mini-list">
              <div class="policy-title">最近持久化调用记录 ({{ skillRuns.length }})</div>
              <div v-for="run in skillRuns.slice(0, 5)" :key="run.run_id" class="run-row-card">
                <div class="tr-head">
                  <code>{{ run.run_id.slice(0, 16) }}</code>
                  <button
                    type="button"
                    class="card-del-btn"
                    :aria-label="`删除技能调用记录 ${run.run_id}`"
                    @click="deleteSkillRun(run.run_id)"
                  >
                    删除 ×
                  </button>
                </div>
                <div class="muted">{{ run.user_prompt || '显式参数调用' }}</div>
              </div>
            </div>
          </template>
        </aside>
      </div>
    </template>

    <!-- Teleported Full-Viewport Centered Create Skill Modal -->
    <Teleport to="body">
      <div
        v-if="showCreateModal"
        class="sk-modal-backdrop"
        role="dialog"
        aria-modal="true"
        aria-label="新建智能体技能"
        @click.self="showCreateModal = false"
      >
        <form class="sk-modal-card" @submit.prevent="confirmCreateSkill">
          <header class="sk-modal-head">
            <h3>新建智能体技能 (Ontology Skill)</h3>
            <button type="button" class="sk-close-btn" aria-label="关闭弹窗" @click="showCreateModal = false">×</button>
          </header>

          <p class="sk-modal-sub">
            选择业务分类与在线绑定的 AIP Logic / Expression 函数，创建后可在高密度目录中按分类、对象或分组快速检索。
          </p>

          <div class="sk-modal-two">
            <label class="sk-modal-field">
              <span>技能名称</span>
              <input
                v-model="createForm.name"
                type="text"
                required
                aria-label="新技能名称"
                placeholder="如：集团关联担保核查技能"
              />
            </label>

            <label class="sk-modal-field">
              <span>业务分类</span>
              <input
                v-model="createForm.category"
                type="text"
                list="sk-modal-categories"
                aria-label="新技能业务分类"
                placeholder="如：关联与担保核查"
              />
            </label>
          </div>

          <datalist id="sk-modal-categories">
            <option v-for="c in suggestedCategories" :key="c" :value="c" />
          </datalist>

          <label class="sk-modal-field">
            <span>在线绑定函数与版本</span>
            <select v-model="createForm.functionKey" required aria-label="新技能绑定函数">
              <option
                v-for="fn in readyFunctions"
                :key="fn.spec.id + '@' + fn.spec.version"
                :value="fn.spec.id + '@' + fn.spec.version"
              >
                [{{ fn.implementation.kind === 'aip_logic' ? 'AIP Logic' : 'Expression' }}] {{ fn.spec.name }} ({{ fn.spec.id }}@{{ fn.spec.version }}{{ fn.spec.status === 'published' ? ' · 已发布' : ' · 草稿' }})
              </option>
            </select>
          </label>

          <label class="sk-modal-field">
            <span>初始触发词（逗号分隔）</span>
            <input
              v-model="createForm.triggersText"
              type="text"
              aria-label="新技能触发词"
              placeholder="如：关联担保, 同控担保复核"
            />
          </label>

          <div class="sk-auto-id">
            <span>技能契约标识</span>
            <code>{{ generatedSkillId }}@1.0.0</code>
          </div>

          <footer class="sk-modal-foot">
            <button type="button" class="sk-btn" @click="showCreateModal = false">取消</button>
            <button type="submit" class="sk-btn primary" :disabled="saving || !readyFunctions.length">
              {{ saving ? '创建中…' : '创建并进入技能工作台' }}
            </button>
          </footer>
        </form>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import AssetGroups from '../AssetGroups.vue'
import GroupFilter from '../GroupFilter.vue'
import ListPagination from '../ListPagination.vue'
import OntologyBadge from '../OntologyBadge.vue'
import { cognitiveFetch } from '../../api/cognitiveFetch'
import { useOntologyDetailNav } from '../../composables/ontologyDetailNav'
import { useLocalList } from '../../composables/useLocalList'

const props = withDefaults(
  defineProps<{
    embedded?: boolean
    selectedSkillId?: string
    selectedSkillVersion?: string
    scopeQuery?: string
    pinnedDraft?: unknown
    candidateBlocked?: boolean
  }>(),
  {
    embedded: false,
    selectedSkillId: '',
    selectedSkillVersion: '',
    scopeQuery: ''
  }
)

const emit = defineEmits<{
  openLogic: [functionId?: string, functionVersion?: string, implKind?: string]
  selectSkill: [skillId: string, version?: string]
  countsChanged: [total: number]
}>()

interface FunctionPortMeta {
  name: string
  type: string
  object_type_ref?: string
  required?: boolean
}

interface FunctionReadScopeMeta {
  object_type: string
}

interface FunctionItemMeta {
  spec: {
    id: string
    name: string
    version: string
    status?: string
    mode?: string
    allowed_reads?: FunctionReadScopeMeta[]
    inputs: FunctionPortMeta[]
    outputs: FunctionPortMeta[]
  }
  implementation: {
    kind: string
  }
  binding_status: string
}

interface SkillParamBinding {
  function_param: string
  entity_type_hint?: string
  default_value?: string
  prompt_if_missing?: string
}

interface SkillDefinition {
  id: string
  name: string
  version: string
  category?: string
  owner?: string
  status?: string
  description?: string
  triggers: string[]
  mounted_surfaces: string[]
  clarification: {
    ambiguous_keywords: string[]
    disambiguation_question: string
    candidate_scopes: string[]
    refuse_override_keywords: string[]
    refusal_template: string
  }
  function_pin: {
    function_id: string
    function_version: string
    param_bindings: SkillParamBinding[]
  }
  response_guide: string
  action_proposal: {
    action_id: string
    trigger_field: string
    trigger_equals: string
    proposal_reason: string
  }
  revision: number
  updated_at?: string
}

interface CandidateEntity {
  id: string
  entity_type: string
  name: string
}

interface SkillStepTrace {
  block_id: string
  title: string
  kind: string
  output_var: string
  state: string
  duration_ms: number
  output_value?: unknown
  detail: string
}

interface DSHCompiledReceipt {
  target_runtime: string
  bundle_dir: string
  allowed_mcp_tools?: string[]
  bundle_digest?: string
}

interface CompiledDSHSkillBundle {
  bundle_dir: string
  skill_md: string
  manifest_json: string
  dsh_mcp_patch_json: string
  allowed_mcp_tools: string[]
  bundle_digest: string
}

interface SkillInvokeResponse {
  run_id?: string
  skill_id: string
  skill_version: string
  status: 'executed' | 'clarification_required'
  called_function_version?: string
  function_digest?: string
  resolved_inputs?: Record<string, unknown>
  missing_params?: string[]
  candidate_scopes?: string[]
  candidate_entities?: CandidateEntity[]
  function_outputs?: Record<string, unknown>
  function_steps?: SkillStepTrace[]
  headline: string
  explanation: string
  refusal_notice?: string
  proposed_action?: {
    action_id?: string
    reason?: string
    [key: string]: unknown
  }
  actions_executed: number
  duration_ms: number
  dsh_bundle?: DSHCompiledReceipt
}

interface SkillRunRecord {
  run_id: string
  skill_id: string
  skill_version: string
  pinned_function: string
  user_prompt: string
  status: string
  resolved_inputs?: Record<string, unknown>
  function_outputs?: Record<string, unknown>
  headline: string
  explanation: string
  refusal_notice?: string
  proposed_action?: Record<string, unknown>
  duration_ms: number
  created_at: string
}

const standardSurfaces = ['全局助手', '授信尽调工作台', '关联分析', '场景办理页']
const defaultCategoryPresets = ['关联与担保核查', '押品与敞口测算', '主体准入与财务', '合规与红线门禁']

const isLiveHttp = typeof window !== 'undefined' && /^https?:$/.test(window.location.protocol)

const skillsList = ref<SkillDefinition[]>([])
const functionsList = ref<FunctionItemMeta[]>([])
const catalogActions = ref<Array<{ id: string; name: string; target_entity: string }>>([])
const catalogEntityTypes = ref<Array<{ id: string; name: string }>>([])

// Directory Facet & Search State (Preserved across Directory <-> Workbench switches!)
const filterMode = ref<'all' | 'published' | 'draft' | 'aip_logic' | 'expression'>('all')
const categoryFilter = ref('')
const objectFilter = ref('')
const surfaceFilter = ref('')
const keyword = ref('')
const sortBy = ref<'updated' | 'name' | 'category'>('updated')

// Mode: Directory (`false`) vs Single-Skill Workbench (`true`)
const inWorkbench = ref(false)
const activeSkill = ref<SkillDefinition | null>(null)
const savedDigest = ref('')
const loading = ref(false)
const saving = ref(false)
const publishing = ref(false)
const deleting = ref(false)
const invoking = ref(false)
const compilingDsh = ref(false)
const rightBenchMode = ref<'invoke' | 'dsh'>('invoke')
const dshFileTab = ref<'md' | 'manifest' | 'cordis'>('md')
const compiledDshBundle = ref<CompiledDSHSkillBundle | null>(null)
const errorMsg = ref('')
const statusMsg = ref('')
const userMessage = ref('请核查青川制造的同控关联担保')
const explicitInputs = reactive<Record<string, string>>({})
const lastInvokeResult = ref<SkillInvokeResponse | null>(null)
const skillRuns = ref<SkillRunRecord[]>([])

const newTriggerText = ref('')
const newAmbiguousText = ref('')
const newRefuseText = ref('')

const showCreateModal = ref(false)
const createForm = reactive({
  name: '',
  category: '关联与担保核查',
  functionKey: '',
  triggersText: ''
})

function skillKey(s: SkillDefinition) {
  return `${s.id}@${s.version}`
}

function entityLabel(id: string): string {
  return catalogEntityTypes.value.find(e => e.id === id)?.name || id
}

async function apiJson(url: string, init?: RequestInit) {
  const res = await cognitiveFetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {})
    }
  })
  if (res.status === 204) return {}
  const text = await res.text()
  const data = text ? JSON.parse(text) : {}
  if (!res.ok) {
    throw new Error(data?.message || `请求失败 (${res.status})`)
  }
  return data
}

function normalizeSkill(raw: any): SkillDefinition {
  return {
    id: String(raw?.id || ''),
    name: String(raw?.name || ''),
    version: String(raw?.version || '1.0.0'),
    category: String(raw?.category || ''),
    owner: raw?.owner || 'local-developer',
    status: raw?.status || 'draft',
    description: String(raw?.description || ''),
    triggers: Array.isArray(raw?.triggers) ? [...raw.triggers] : [],
    mounted_surfaces: Array.isArray(raw?.mounted_surfaces) ? [...raw.mounted_surfaces] : [],
    clarification: {
      ambiguous_keywords: Array.isArray(raw?.clarification?.ambiguous_keywords)
        ? [...raw.clarification.ambiguous_keywords]
        : [],
      disambiguation_question: String(raw?.clarification?.disambiguation_question || ''),
      candidate_scopes: Array.isArray(raw?.clarification?.candidate_scopes)
        ? [...raw.clarification.candidate_scopes]
        : [],
      refuse_override_keywords: Array.isArray(raw?.clarification?.refuse_override_keywords)
        ? [...raw.clarification.refuse_override_keywords]
        : [],
      refusal_template: String(raw?.clarification?.refusal_template || '')
    },
    function_pin: {
      function_id: String(raw?.function_pin?.function_id || ''),
      function_version: String(raw?.function_pin?.function_version || ''),
      param_bindings: Array.isArray(raw?.function_pin?.param_bindings)
        ? raw.function_pin.param_bindings.map((p: any) => ({
            function_param: String(p?.function_param || ''),
            entity_type_hint: String(p?.entity_type_hint || ''),
            default_value: String(p?.default_value || ''),
            prompt_if_missing: String(p?.prompt_if_missing || '')
          }))
        : []
    },
    response_guide: String(raw?.response_guide || ''),
    action_proposal: {
      action_id: String(raw?.action_proposal?.action_id || ''),
      trigger_field: String(raw?.action_proposal?.trigger_field || ''),
      trigger_equals: String(raw?.action_proposal?.trigger_equals || ''),
      proposal_reason: String(raw?.action_proposal?.proposal_reason || '')
    },
    revision: Number(raw?.revision || 0),
    updated_at: raw?.updated_at
  }
}

const readyFunctions = computed(() =>
  functionsList.value.filter(f => f.binding_status === 'ready')
)

function findSkillFunction(sk: SkillDefinition): FunctionItemMeta | undefined {
  return (
    functionsList.value.find(
      f => f.spec.id === sk.function_pin.function_id && f.spec.version === sk.function_pin.function_version
    ) || functionsList.value.find(f => f.spec.id === sk.function_pin.function_id)
  )
}

function skillFunctionKind(sk: SkillDefinition): string {
  return findSkillFunction(sk)?.implementation.kind === 'aip_logic' ? 'aip_logic' : 'expression'
}

function skillRelatedObjects(sk: SkillDefinition): string[] {
  const set = new Set<string>()
  for (const pb of sk.function_pin.param_bindings) {
    if (pb.entity_type_hint) set.add(pb.entity_type_hint)
  }
  const fn = findSkillFunction(sk)
  if (fn) {
    for (const ar of fn.spec.allowed_reads || []) {
      if (ar.object_type) set.add(ar.object_type)
    }
    for (const inp of fn.spec.inputs || []) {
      if (inp.object_type_ref) set.add(inp.object_type_ref)
    }
  }
  if (sk.action_proposal.action_id) {
    const act = catalogActions.value.find(a => a.id === sk.action_proposal.action_id)
    if (act?.target_entity) set.add(act.target_entity)
  }
  return Array.from(set)
}

const publishedSkillCount = computed(
  () => skillsList.value.filter(s => s.status === 'published').length
)

function countByImplKind(kind: 'aip_logic' | 'expression'): number {
  return skillsList.value.filter(s => skillFunctionKind(s) === kind).length
}

const suggestedCategories = computed(() => {
  const set = new Set<string>(defaultCategoryPresets)
  for (const sk of skillsList.value) {
    if (sk.category?.trim()) set.add(sk.category.trim())
  }
  return Array.from(set)
})

// ── Dynamic Multi-Dimensional Facet Aggregations ──
const categoryFacets = computed(() => {
  const counts = new Map<string, number>()
  for (const sk of skillsList.value) {
    const cat = sk.category?.trim() || '未分类'
    counts.set(cat, (counts.get(cat) || 0) + 1)
  }
  return Array.from(counts.entries())
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name, 'zh-CN'))
})

const objectFacets = computed(() => {
  const counts = new Map<string, number>()
  for (const sk of skillsList.value) {
    for (const oid of skillRelatedObjects(sk)) {
      counts.set(oid, (counts.get(oid) || 0) + 1)
    }
  }
  return Array.from(counts.entries())
    .map(([id, count]) => ({ id, name: entityLabel(id), count }))
    .sort((a, b) => b.count - a.count || a.id.localeCompare(b.id))
})

const hasActiveFilters = computed(() =>
  Boolean(
    keyword.value.trim() ||
      filterMode.value !== 'all' ||
      categoryFilter.value ||
      objectFilter.value ||
      surfaceFilter.value
  )
)

function clearAllFilters() {
  keyword.value = ''
  filterMode.value = 'all'
  categoryFilter.value = ''
  objectFilter.value = ''
  surfaceFilter.value = ''
}

const filteredSkills = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  const matched = skillsList.value.filter(sk => {
    if (filterMode.value === 'published' && sk.status !== 'published') return false
    if (filterMode.value === 'draft' && sk.status === 'published') return false
    if (filterMode.value === 'aip_logic' && skillFunctionKind(sk) !== 'aip_logic') return false
    if (filterMode.value === 'expression' && skillFunctionKind(sk) !== 'expression') return false
    if (categoryFilter.value && (sk.category?.trim() || '未分类') !== categoryFilter.value) return false
    if (objectFilter.value && !skillRelatedObjects(sk).includes(objectFilter.value)) return false
    if (surfaceFilter.value && !sk.mounted_surfaces.includes(surfaceFilter.value)) return false
    if (!q) return true
    const objs = skillRelatedObjects(sk).map(o => `${o} ${entityLabel(o)}`).join(' ')
    const hay = [
      sk.name,
      sk.id,
      sk.category || '',
      sk.description || '',
      sk.function_pin.function_id,
      objs,
      ...sk.triggers,
      ...sk.mounted_surfaces
    ]
      .join(' ')
      .toLowerCase()
    return hay.includes(q)
  })

  return [...matched].sort((a, b) => {
    if (sortBy.value === 'name') {
      return a.name.localeCompare(b.name, 'zh-CN')
    }
    if (sortBy.value === 'category') {
      return (a.category || '未分类').localeCompare(b.category || '未分类', 'zh-CN') || a.name.localeCompare(b.name, 'zh-CN')
    }
    return String(b.updated_at || '').localeCompare(String(a.updated_at || '')) || a.id.localeCompare(b.id)
  })
})

const skillPage = useLocalList(
  () => filteredSkills.value,
  () => [keyword.value, filterMode.value, categoryFilter.value, objectFilter.value, surfaceFilter.value, sortBy.value]
)

const uniqueFunctionGroups = computed(() => {
  const byId = new Map<string, { id: string; name: string; kind: string; versions: FunctionItemMeta[] }>()
  for (const fn of readyFunctions.value) {
    const existing = byId.get(fn.spec.id)
    if (existing) {
      existing.versions.push(fn)
    } else {
      byId.set(fn.spec.id, {
        id: fn.spec.id,
        name: fn.spec.name,
        kind: fn.implementation.kind,
        versions: [fn]
      })
    }
  }
  for (const g of byId.values()) {
    g.versions.sort((a, b) => b.spec.version.localeCompare(a.spec.version))
  }
  return Array.from(byId.values())
})

const versionsForPinnedFunction = computed(() => {
  const fid = activeSkill.value?.function_pin.function_id
  if (!fid) return []
  return uniqueFunctionGroups.value.find(g => g.id === fid)?.versions || []
})

const boundFunctionDef = computed<FunctionItemMeta | null>(() => {
  const pin = activeSkill.value?.function_pin
  if (!pin) return null
  return (
    readyFunctions.value.find(
      f => f.spec.id === pin.function_id && f.spec.version === pin.function_version
    ) || null
  )
})

const availableTemplatePlaceholders = computed(() => {
  const fn = boundFunctionDef.value
  if (!fn) return []
  return [...fn.spec.inputs.map(p => p.name), ...fn.spec.outputs.map(p => p.name)]
})

const isImmutablePublished = computed(() => activeSkill.value?.status === 'published')

const isDirty = computed(() => {
  if (!activeSkill.value) return false
  if (activeSkill.value.revision === 0) return true
  return JSON.stringify(activeSkill.value) !== savedDigest.value
})

const boundFunctionIsPublished = computed(
  () => boundFunctionDef.value?.spec.status === 'published'
)

function bumpPatchVersion(ver: string, used: string[]): string {
  const set = new Set(used)
  const parts = ver.split('.').map(n => Number(n))
  const major = parts[0] || 1
  const minor = parts[1] || 0
  let patch = (parts[2] || 0) + 1
  while (set.has(`${major}.${minor}.${patch}`)) patch++
  return `${major}.${minor}.${patch}`
}

function syncParamBindingsWithFunction(skill: SkillDefinition, fn: FunctionItemMeta | null) {
  if (!fn) return
  const oldMap = new Map(skill.function_pin.param_bindings.map(b => [b.function_param, b]))
  skill.function_pin.param_bindings = fn.spec.inputs.map(inp => {
    const prev = oldMap.get(inp.name)
    return {
      function_param: inp.name,
      entity_type_hint: prev?.entity_type_hint || (inp.name.includes('subject') ? 'Organization' : ''),
      default_value: prev?.default_value || (inp.type === 'date' ? '2026-12-24' : ''),
      prompt_if_missing: prev?.prompt_if_missing || `请提供参数 ${inp.name} (${inp.type})`
    }
  })
  for (const k of Object.keys(explicitInputs)) delete explicitInputs[k]
  for (const inp of fn.spec.inputs) {
    explicitInputs[inp.name] = ''
  }
}

function onSelectPinnedFunctionId(nextFnId: string) {
  if (!activeSkill.value) return
  const group = uniqueFunctionGroups.value.find(g => g.id === nextFnId)
  if (!group) return
  const preferred = group.versions.find(v => v.spec.status === 'published') || group.versions[0]
  if (!preferred) return
  activeSkill.value.function_pin.function_id = preferred.spec.id
  activeSkill.value.function_pin.function_version = preferred.spec.version
  syncParamBindingsWithFunction(activeSkill.value, preferred)
  if (
    activeSkill.value.action_proposal.trigger_field &&
    !preferred.spec.outputs.some(o => o.name === activeSkill.value!.action_proposal.trigger_field)
  ) {
    activeSkill.value.action_proposal.trigger_field = preferred.spec.outputs[0]?.name || ''
  }
}

function onSelectPinnedFunctionVersion(nextVer: string) {
  if (!activeSkill.value) return
  activeSkill.value.function_pin.function_version = nextVer
  const fn = readyFunctions.value.find(
    f => f.spec.id === activeSkill.value!.function_pin.function_id && f.spec.version === nextVer
  )
  syncParamBindingsWithFunction(activeSkill.value, fn || null)
}

function hydrateWorkbenchSkill(item: SkillDefinition, runPreview = true) {
  const cloned = normalizeSkill(JSON.parse(JSON.stringify(item)))
  activeSkill.value = cloned
  syncParamBindingsWithFunction(cloned, boundFunctionDef.value)
  savedDigest.value = JSON.stringify(cloned)
  errorMsg.value = ''
  lastInvokeResult.value = null
  compiledDshBundle.value = null
  rightBenchMode.value = 'invoke'
  if (cloned.id.includes('ltv') || cloned.function_pin.function_id.includes('ltv')) {
    userMessage.value = '测算风险敞口与押品评估净值的抵质押率'
    explicitInputs.exposure_amount_fen = '4500000000'
    explicitInputs.appraised_value_fen = '6000000000'
  } else {
    userMessage.value = '请核查青川制造的同控关联担保'
  }
  void loadSkillRuns(cloned.id)
  if (runPreview) {
    void invokeLiveSkill()
  }
}

function openSkillWorkbench(item: SkillDefinition) {
  inWorkbench.value = true
  hydrateWorkbenchSkill(item, true)
  emit('selectSkill', item.id, item.version)
}

useOntologyDetailNav(() => {
  if (!props.embedded || !inWorkbench.value || !activeSkill.value) return null
  const sk = activeSkill.value
  return {
    backLabel: '返回智能体技能',
    title: sk.name || sk.id,
    subtitle: `${sk.id}@${sk.version}`,
    badgeKind: sk.id,
    badgeResource: 'function',
    statusLabel: sk.status === 'published' ? '已发布' : '草稿',
    statusTone: sk.status === 'published' ? 'ok' : 'pending',
    summary: [
      { label: '绑定函数', value: `${sk.function_pin.function_id}@${sk.function_pin.function_version}` },
      { label: '意图护栏', value: `${sk.triggers.length} 触发 · ${sk.clarification.refuse_override_keywords.length} 拒止` },
      { label: '投放位置', value: sk.mounted_surfaces.join(' / ') || '全局助手' },
      { label: '实测记录', value: `${skillRuns.value.length} 条持久化回执` }
    ],
    tabs: [],
    activeTab: 'closed-loop',
    onBack: backToDirectory,
    onSelectTab: () => {}
  }
})

function backToDirectory() {
  if (isDirty.value && !window.confirm('当前技能有未保存修改，确定返回技能目录？')) return
  inWorkbench.value = false
  statusMsg.value = ''
  errorMsg.value = ''
  emit('selectSkill', '')
}

function toggleMountedSurface(sf: string) {
  if (!activeSkill.value || isImmutablePublished.value) return
  const idx = activeSkill.value.mounted_surfaces.indexOf(sf)
  if (idx >= 0) activeSkill.value.mounted_surfaces.splice(idx, 1)
  else activeSkill.value.mounted_surfaces.push(sf)
}

function deriveNextSkillVersion() {
  if (!activeSkill.value) return
  const sameIdVers = skillsList.value
    .filter(s => s.id === activeSkill.value!.id)
    .map(s => s.version)
  const copy = normalizeSkill(JSON.parse(JSON.stringify(activeSkill.value)))
  copy.version = bumpPatchVersion(copy.version, sameIdVers)
  copy.status = 'draft'
  copy.revision = 0
  activeSkill.value = copy
  statusMsg.value = `已派生新草稿版本 v${copy.version}（点击保存草稿写入数据库）`
}

async function loadSkillRuns(skillId: string) {
  if (!isLiveHttp || !skillId) return
  try {
    const res = await apiJson(`/api/cognitive/skills/${encodeURIComponent(skillId)}/runs${props.scopeQuery}`)
    skillRuns.value = Array.isArray(res?.items) ? res.items : []
  } catch {
    skillRuns.value = []
  }
}

async function loadAll(preferredKey?: string) {
  if (!isLiveHttp) return
  loading.value = true
  errorMsg.value = ''
  try {
    const qs = props.scopeQuery || ''
    const [skRes, fnRes, catRes] = await Promise.allSettled([
      apiJson(`/api/cognitive/skills${qs}`),
      apiJson(`/api/cognitive/functions${qs}`),
      apiJson(`/api/cognitive/skills/catalog${qs}`)
    ])

    if (fnRes.status === 'fulfilled' && Array.isArray(fnRes.value?.items)) {
      functionsList.value = fnRes.value.items
    }
    if (catRes.status === 'fulfilled') {
      catalogActions.value = Array.isArray(catRes.value?.actions) ? catRes.value.actions : []
      catalogEntityTypes.value = Array.isArray(catRes.value?.entity_types) ? catRes.value.entity_types : []
    }
    if (skRes.status === 'fulfilled' && Array.isArray(skRes.value?.items)) {
      skillsList.value = skRes.value.items.map((x: any) => normalizeSkill(x))
      emit('countsChanged', skillsList.value.length)

      if (preferredKey) {
        const matched = skillsList.value.find(s => skillKey(s) === preferredKey)
        if (matched) {
          inWorkbench.value = true
          hydrateWorkbenchSkill(matched, true)
          return
        }
      }

      if (props.selectedSkillId) {
        const matched = skillsList.value.find(
          s =>
            s.id === props.selectedSkillId &&
            (!props.selectedSkillVersion || s.version === props.selectedSkillVersion)
        )
        if (matched) {
          inWorkbench.value = true
          hydrateWorkbenchSkill(matched, true)
          return
        }
      }

      if (inWorkbench.value && activeSkill.value) {
        const currentMatch = skillsList.value.find(s => skillKey(s) === skillKey(activeSkill.value!))
        if (currentMatch) {
          hydrateWorkbenchSkill(currentMatch, false)
        } else {
          inWorkbench.value = false
          activeSkill.value = null
        }
      }
    }
  } catch (e) {
    errorMsg.value = e instanceof Error ? e.message : '读取智能体技能目录失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.scopeQuery,
  () => {
    void loadAll()
  }
)

watch(
  () => [props.selectedSkillId, props.selectedSkillVersion],
  ([nextId, nextVer]) => {
    if (!nextId) {
      inWorkbench.value = false
      return
    }
    const matched = skillsList.value.find(
      s => s.id === nextId && (!nextVer || s.version === nextVer)
    )
    if (matched && (!activeSkill.value || skillKey(activeSkill.value) !== skillKey(matched) || !inWorkbench.value)) {
      inWorkbench.value = true
      hydrateWorkbenchSkill(matched, true)
    }
  }
)

onMounted(() => {
  void loadAll()
})

function addTriggerChip() {
  if (!activeSkill.value) return
  const v = newTriggerText.value.trim()
  if (v && !activeSkill.value.triggers.includes(v)) {
    activeSkill.value.triggers.push(v)
  }
  newTriggerText.value = ''
}

function addAmbiguousChip() {
  if (!activeSkill.value) return
  const v = newAmbiguousText.value.trim()
  if (v && !activeSkill.value.clarification.ambiguous_keywords.includes(v)) {
    activeSkill.value.clarification.ambiguous_keywords.push(v)
  }
  newAmbiguousText.value = ''
}

function addRefuseChip() {
  if (!activeSkill.value) return
  const v = newRefuseText.value.trim()
  if (v && !activeSkill.value.clarification.refuse_override_keywords.includes(v)) {
    activeSkill.value.clarification.refuse_override_keywords.push(v)
  }
  newRefuseText.value = ''
}

function removeChip(list: string[], idx: number) {
  list.splice(idx, 1)
}

function insertTemplateVar(name: string) {
  if (!activeSkill.value || isImmutablePublished.value) return
  const token = `{{${name}}}`
  activeSkill.value.response_guide = activeSkill.value.response_guide
    ? `${activeSkill.value.response_guide} ${token}`
    : token
}

async function saveSkillDraft() {
  if (!isLiveHttp || !activeSkill.value || saving.value || isImmutablePublished.value) return
  saving.value = true
  errorMsg.value = ''
  statusMsg.value = ''
  try {
    const qs = props.scopeQuery || ''
    const payload = JSON.parse(JSON.stringify(activeSkill.value))
    payload.status = 'draft'
    const isNew = payload.revision === 0
    const url = isNew
      ? `/api/cognitive/skills${qs}`
      : `/api/cognitive/skills/${encodeURIComponent(payload.id)}${qs}`
    const savedRaw = await apiJson(url, {
      method: isNew ? 'POST' : 'PATCH',
      body: JSON.stringify(payload)
    })
    const saved = normalizeSkill(savedRaw)
    const idx = skillsList.value.findIndex(s => skillKey(s) === skillKey(saved))
    if (idx >= 0) skillsList.value[idx] = saved
    else skillsList.value.unshift(saved)
    emit('countsChanged', skillsList.value.length)
    activeSkill.value = JSON.parse(JSON.stringify(saved))
    savedDigest.value = JSON.stringify(activeSkill.value)
    statusMsg.value = `已保存至数据库 (${saved.id}@${saved.version} · r${saved.revision})`
  } catch (e) {
    errorMsg.value = e instanceof Error ? `保存失败：${e.message}` : '保存失败'
  } finally {
    saving.value = false
  }
}

async function publishCurrentSkill() {
  if (!isLiveHttp || !activeSkill.value || publishing.value || isImmutablePublished.value) return
  publishing.value = true
  errorMsg.value = ''
  statusMsg.value = ''
  try {
    if (activeSkill.value.revision === 0 || isDirty.value) {
      await saveSkillDraft()
      if (errorMsg.value) return
    }
    const qs = props.scopeQuery || ''
    const publishedRaw = await apiJson(
      `/api/cognitive/skills/${encodeURIComponent(activeSkill.value.id)}/publish${qs}`,
      {
        method: 'POST',
        body: JSON.stringify({ version: activeSkill.value.version })
      }
    )
    const published = normalizeSkill(publishedRaw)
    const idx = skillsList.value.findIndex(s => skillKey(s) === skillKey(published))
    if (idx >= 0) skillsList.value[idx] = published
    activeSkill.value = JSON.parse(JSON.stringify(published))
    savedDigest.value = JSON.stringify(activeSkill.value)
    statusMsg.value = `技能已发布冻结 (${published.id}@${published.version})`
  } catch (e) {
    errorMsg.value = e instanceof Error ? `发布被阻断：${e.message}` : '发布技能失败'
  } finally {
    publishing.value = false
  }
}

function withVersionParam(qs: string, version: string): string {
  const clean = qs.startsWith('?') ? qs.slice(1) : qs
  const params = new URLSearchParams(clean)
  params.set('version', version)
  return `?${params.toString()}`
}

async function deleteSkillFromCatalog(target: SkillDefinition) {
  if (!isLiveHttp || deleting.value || target.status === 'published') return
  deleting.value = true
  errorMsg.value = ''
  statusMsg.value = ''
  try {
    await apiJson(
      `/api/cognitive/skills/${encodeURIComponent(target.id)}${withVersionParam(props.scopeQuery, target.version)}`,
      { method: 'DELETE' }
    )
    const removedKey = skillKey(target)
    skillsList.value = skillsList.value.filter(s => skillKey(s) !== removedKey)
    emit('countsChanged', skillsList.value.length)
    statusMsg.value = `已从数据库删除技能草稿 ${removedKey}`
    if (activeSkill.value && skillKey(activeSkill.value) === removedKey) {
      inWorkbench.value = false
      activeSkill.value = null
      lastInvokeResult.value = null
      emit('selectSkill', '')
    }
  } catch (e) {
    errorMsg.value = e instanceof Error ? `删除失败：${e.message}` : '删除失败'
  } finally {
    deleting.value = false
  }
}

async function deleteCurrentSkillDraft() {
  if (!activeSkill.value || activeSkill.value.revision === 0) return
  await deleteSkillFromCatalog(activeSkill.value)
}

const activeDshBundleContent = computed(() => {
  if (!compiledDshBundle.value) return ''
  if (dshFileTab.value === 'manifest') return compiledDshBundle.value.manifest_json
  if (dshFileTab.value === 'cordis') return compiledDshBundle.value.dsh_mcp_patch_json
  return compiledDshBundle.value.skill_md
})

async function compileSkillToDSH() {
  if (!isLiveHttp || !activeSkill.value || compilingDsh.value) return
  rightBenchMode.value = 'dsh'
  compilingDsh.value = true
  errorMsg.value = ''
  try {
    const payloadDef = JSON.parse(JSON.stringify(activeSkill.value))
    if (payloadDef.status !== 'published') payloadDef.status = 'draft'
    const origin = typeof window !== 'undefined' ? window.location.origin : 'http://127.0.0.1:5492'
    const bundle: CompiledDSHSkillBundle = await apiJson(
      `/api/cognitive/skills/${encodeURIComponent(activeSkill.value.id)}/dsh-bundle${props.scopeQuery}`,
      {
        method: 'POST',
        body: JSON.stringify({
          definition: payloadDef,
          mcp_endpoint_url: `${origin}/api/osdk/v2/apps/default-osdk-app/mcp`
        })
      }
    )
    compiledDshBundle.value = bundle
  } catch (e) {
    errorMsg.value = e instanceof Error ? `编译 DSH 技能包失败：${e.message}` : '编译 DSH 技能包失败'
  } finally {
    compilingDsh.value = false
  }
}

function downloadCompiledSkillMd() {
  if (!compiledDshBundle.value || !activeSkill.value) return
  const blob = new Blob([compiledDshBundle.value.skill_md], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${activeSkill.value.id}-SKILL.md`
  a.click()
  URL.revokeObjectURL(url)
}

async function invokeLiveSkill() {
  if (!isLiveHttp || !activeSkill.value || invoking.value) return
  invoking.value = true
  errorMsg.value = ''
  try {
    const cleanInputs: Record<string, string> = {}
    for (const [k, v] of Object.entries(explicitInputs)) {
      if (String(v ?? '').trim() !== '') {
        cleanInputs[k] = String(v).trim()
      }
    }
    const payloadDef = JSON.parse(JSON.stringify(activeSkill.value))
    if (payloadDef.status !== 'published') {
      payloadDef.status = 'draft'
    }
    const res: SkillInvokeResponse = await apiJson(
      `/api/cognitive/skills/${encodeURIComponent(activeSkill.value.id)}/invoke${props.scopeQuery}`,
      {
        method: 'POST',
        body: JSON.stringify({
          definition: payloadDef,
          message: userMessage.value,
          inputs: cleanInputs
        })
      }
    )
    lastInvokeResult.value = res
    await loadSkillRuns(activeSkill.value.id)
  } catch (e) {
    errorMsg.value = e instanceof Error ? `调用失败：${e.message}` : '调用失败'
  } finally {
    invoking.value = false
  }
}

function clearExplicitInputs() {
  for (const k of Object.keys(explicitInputs)) {
    explicitInputs[k] = ''
  }
}

function applyPresetPrompt(promptText: string, clearExplicit = true) {
  userMessage.value = promptText
  if (clearExplicit) {
    clearExplicitInputs()
  }
  void invokeLiveSkill()
}

function pickDisambiguatedEntity(ent: CandidateEntity) {
  const firstMissing = lastInvokeResult.value?.missing_params?.[0]
  if (firstMissing) {
    explicitInputs[firstMissing] = ent.id
  } else {
    userMessage.value = `${userMessage.value} (${ent.id})`
  }
  void invokeLiveSkill()
}

async function deleteSkillRun(runId: string) {
  if (!isLiveHttp || !activeSkill.value) return
  try {
    await apiJson(
      `/api/cognitive/skills/${encodeURIComponent(activeSkill.value.id)}/runs/${encodeURIComponent(runId)}${props.scopeQuery}`,
      { method: 'DELETE' }
    )
    skillRuns.value = skillRuns.value.filter(r => r.run_id !== runId)
  } catch (e) {
    errorMsg.value = e instanceof Error ? `删除运行记录失败：${e.message}` : '删除运行记录失败'
  }
}

function openCreateSkillModal(presetFunctionKey?: string, presetName?: string) {
  createForm.name = presetName || ''
  createForm.category = categoryFilter.value && categoryFilter.value !== '未分类' ? categoryFilter.value : '关联与担保核查'
  createForm.triggersText = ''
  if (presetFunctionKey) {
    createForm.functionKey = presetFunctionKey
  } else {
    const firstGroup = uniqueFunctionGroups.value[0]
    const firstFn = firstGroup?.versions.find(v => v.spec.status === 'published') || firstGroup?.versions[0]
    createForm.functionKey = firstFn ? `${firstFn.spec.id}@${firstFn.spec.version}` : ''
  }
  showCreateModal.value = true
}

const generatedSkillId = computed(() => {
  const ascii = (createForm.name.match(/[A-Za-z][A-Za-z0-9]*/g) || []).join('_').toLowerCase().slice(0, 22)
  const existing = new Set(skillsList.value.map(s => s.id.toLowerCase()))
  if (ascii.length >= 2 && !existing.has(`skill_${ascii}`)) {
    return `skill_${ascii}`
  }
  let seq = 1
  while (existing.has(`skill_credit_${String(seq).padStart(2, '0')}`)) seq++
  return `skill_credit_${String(seq).padStart(2, '0')}`
})

async function confirmCreateSkill() {
  if (!createForm.name.trim() || !createForm.functionKey || saving.value) return
  const [fnId, fnVer] = createForm.functionKey.split('@')
  const fn = readyFunctions.value.find(f => f.spec.id === fnId && f.spec.version === fnVer)
  if (!fn) return
  saving.value = true
  errorMsg.value = ''
  try {
    const id = generatedSkillId.value
    const parsedTriggers = createForm.triggersText
      .split(/[,，]/)
      .map(s => s.trim())
      .filter(Boolean)
    const triggers = parsedTriggers.length ? parsedTriggers : [createForm.name.trim()]

    const payload: SkillDefinition = {
      id,
      name: createForm.name.trim(),
      version: '1.0.0',
      category: createForm.category.trim() || '关联与担保核查',
      status: 'draft',
      description: `在线绑定函数 ${fn.spec.name} (${fn.spec.id}@${fn.spec.version}) 的智能体执业技能。`,
      triggers,
      mounted_surfaces: ['全局助手'],
      clarification: {
        ambiguous_keywords: [],
        disambiguation_question: '',
        candidate_scopes: [],
        refuse_override_keywords: ['直接落账', '跳过审批'],
        refusal_template: '已拒绝越权直写指令：Skill 仅调用绑定函数输出核查结论。'
      },
      function_pin: {
        function_id: fn.spec.id,
        function_version: fn.spec.version,
        param_bindings: fn.spec.inputs.map(inp => ({
          function_param: inp.name,
          entity_type_hint: inp.name.includes('subject') ? 'Organization' : '',
          default_value: inp.type === 'date' ? '2026-12-24' : '',
          prompt_if_missing: `请补充参数 ${inp.name} (${inp.type})`
        }))
      },
      response_guide: fn.spec.outputs.map(o => `${o.name}: {{${o.name}}}`).join(' · '),
      action_proposal: {
        action_id: '',
        trigger_field: fn.spec.outputs[0]?.name || '',
        trigger_equals: '',
        proposal_reason: ''
      },
      revision: 0
    }
    const savedRaw = await apiJson(`/api/cognitive/skills${props.scopeQuery}`, {
      method: 'POST',
      body: JSON.stringify(payload)
    })
    const saved = normalizeSkill(savedRaw)
    skillsList.value.unshift(saved)
    emit('countsChanged', skillsList.value.length)
    showCreateModal.value = false
    openSkillWorkbench(saved)
    statusMsg.value = `已创建技能草稿 ${saved.id}@${saved.version}`
  } catch (e) {
    errorMsg.value = e instanceof Error ? `创建技能失败：${e.message}` : '创建技能失败'
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.skills-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}

html[data-theme='dark'] .skills-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}

.skills-page *,
.skills-page *::before,
.skills-page *::after {
  box-sizing: border-box;
}

h1, h2, h3, p, pre {
  margin: 0;
}

code, pre, .mono-input {
  font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace;
}

/* Top Hero Card */
.hero-card {
  display: grid;
  gap: 13px;
  padding: 16px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
}

.bar, .title-group, .bar-tools, .filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}

h1 {
  font-size: 20px;
  font-weight: 720;
  letter-spacing: -0.2px;
}

.subtitle-chip {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12px;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 620;
}

.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}

html[data-theme='dark'] .status-pill.ok {
  color: #34d399;
}

.status-dot {
  width: 6.5px;
  height: 6.5px;
  border-radius: 999px;
  background: currentColor;
}

.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-main);
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
}

.btn:hover:enabled, .ghost-link:hover {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--wash);
}

.btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #ffffff;
}

.btn.primary:hover:enabled {
  filter: brightness(0.94);
  color: #ffffff;
  background: var(--accent);
}

.btn.danger {
  color: #b91c1c;
  border-color: rgba(239, 68, 68, 0.35);
  background: rgba(239, 68, 68, 0.08);
}

.btn.small {
  padding: 4px 10px;
  font-size: 12px;
  border-radius: 7px;
}

.btn.small.surface-on {
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  color: var(--accent);
}

.full-btn {
  width: 100%;
  min-height: 35px;
}

.btn:disabled {
  opacity: 0.52;
  cursor: not-allowed;
}

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 35px;
  padding: 0 11px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
}

.wide-search {
  flex: 1 1 320px;
  max-width: 480px;
}

.search:focus-within {
  border-color: var(--accent);
  background: var(--surface);
}

.search svg {
  width: 15px;
  height: 15px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.85;
  flex: none;
}

.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: 12.5px inherit;
}

.clear-inline-btn {
  border: 0;
  padding: 2px 6px;
  border-radius: 5px;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.mode-pills, .tab-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.mode-pills button, .tab-pills button {
  padding: 5px 10px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}

.mode-pills button.active, .tab-pills button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}

.sort-pick {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--ink-sub);
}

.sort-pick select {
  height: 33px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12px inherit;
}

.banner {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12.5px;
}

.banner.err {
  color: #b91c1c;
  border-color: rgba(239, 68, 68, 0.35);
}

.banner.info {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
}

/* ── STAGE A: Full-Viewport Zero-Void Directory Layout (Facet | Table+Dock | Inspector) ── */
.filter-right-tools {
  display: inline-flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 8px;
}

.compact-search {
  width: 248px;
  flex: none;
}

.directory-layout {
  margin-top: 12px;
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr) 308px;
  gap: 12px;
  align-items: start;
}

@media (max-width: 1240px) {
  .directory-layout {
    grid-template-columns: 180px minmax(0, 1fr);
  }
  .skill-inspector {
    grid-column: 1 / -1;
  }
}

.facet-sidebar {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.facet-scroll-body {
  display: grid;
  gap: 12px;
}

.facet-footer-card {
  margin-top: auto;
  padding: 10px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  display: grid;
  gap: 6px;
  font-size: 11.5px;
}

.ff-title {
  font-weight: 660;
  color: var(--ink-main);
  margin-bottom: 2px;
}

.ff-metric {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--ink-sub);
}

.ff-metric b {
  color: var(--ink-main);
  font-weight: 640;
}

.facet-group {
  display: grid;
  gap: 3px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}

.facet-heading {
  padding: 0 8px 4px;
  font-size: 11.5px;
  font-weight: 650;
  color: var(--ink-sub);
}

.facet-item {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 9px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--ink-main);
  font: 550 12.5px/1.3 inherit;
  text-align: left;
  cursor: pointer;
}

.facet-item:hover {
  background: var(--surface-2);
}

.facet-item.active {
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 28%, transparent);
  color: var(--accent);
  font-weight: 650;
}

.facet-item small {
  color: var(--ink-sub);
  font-size: 11.5px;
  flex: none;
}

.facet-item.active small {
  color: var(--accent);
}

.facet-obj-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* High-Density Table Panel */
.table-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.table-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 11px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12.5px;
}

.toolbar-summary {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.active-filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 600;
}

.active-filter-chip button {
  border: 0;
  padding: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  font-size: 13px;
  line-height: 1;
}

.table-empty {
  padding: 44px 24px;
  display: grid;
  justify-items: center;
  text-align: center;
  gap: 10px;
}

.table-scroll {
  width: 100%;
  overflow-x: auto;
}

.skills-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12.5px;
}

.skills-table th {
  padding: 9px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 650;
  white-space: nowrap;
}

.skills-table td {
  padding: 9px 10px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}

.skill-row {
  cursor: pointer;
  transition: background-color 0.12s ease;
}

.skill-row:hover {
  background: var(--surface-2);
}

.skill-row.previewed {
  background: color-mix(in srgb, var(--accent) 6%, var(--surface));
}

.pager-pin {
  border-top: 1px solid var(--border);
  background: var(--surface-2);
}

.catalog-fill-dock {
  margin-top: auto;
  padding: 14px 16px;
  border-top: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-2) 65%, var(--surface));
  display: grid;
  gap: 14px;
}

.dock-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-bottom: 8px;
}

.dock-head strong {
  font-size: 12.5px;
  font-weight: 660;
  color: var(--ink-main);
}

.dock-head span {
  font-size: 11.5px;
  color: var(--ink-sub);
}

.candidate-fn-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 8px;
}

.candidate-fn-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
}

.cfn-meta {
  display: grid;
  gap: 3px;
  min-width: 0;
}

.cfn-title-line {
  display: flex;
  align-items: center;
  gap: 6px;
}

.cfn-title-line strong {
  font-size: 12.5px;
  font-weight: 640;
  color: var(--ink-main);
}

.cfn-meta code {
  font-size: 11px;
  color: var(--ink-sub);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.surface-matrix-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.surface-tile {
  display: grid;
  gap: 4px;
  padding: 9px 11px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  text-align: left;
  font: inherit;
  cursor: pointer;
}

.surface-tile:hover {
  border-color: var(--accent);
}

.surface-tile.active {
  border-color: var(--accent);
  background: var(--wash);
}

.st-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.st-top strong {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--ink-main);
}

.candidate-fn-card .btn {
  white-space: nowrap;
  flex: none;
}

.count-chip {
  font-size: 11px;
  font-weight: 620;
  color: var(--accent);
  background: var(--wash);
  padding: 1px 7px;
  border-radius: 999px;
  white-space: nowrap;
  flex: none;
}

.surface-tile small {
  font-size: 11px;
  color: var(--ink-sub);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Right Skill Contract Inspector */
.skill-inspector {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.inspector-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 15px 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
}

.insp-head {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.insp-title {
  min-width: 0;
}

.insp-title h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 680;
  color: var(--ink-main);
}

.insp-title code {
  font-size: 11.5px;
  color: var(--ink-sub);
}

.insp-desc {
  margin: 0;
  font-size: 12px;
  color: var(--ink-sub);
  line-height: 1.55;
}

.insp-kv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px;
}

.insp-kv {
  display: grid;
  gap: 2px;
  padding: 7px 9px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}

.insp-kv.full {
  grid-column: 1 / -1;
}

.insp-kv span {
  font-size: 11px;
  color: var(--ink-sub);
}

.insp-kv b,
.insp-kv code {
  font-size: 12px;
  font-weight: 620;
  color: var(--ink-main);
}

.insp-block {
  display: grid;
  gap: 6px;
}

.insp-block-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 650;
  color: var(--ink-main);
}

.insp-block-title small {
  font-size: 11px;
  font-weight: 500;
  color: var(--ink-sub);
}

.insp-param-list {
  display: grid;
  gap: 5px;
}

.insp-param-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}

.insp-param-row span {
  color: var(--ink-sub);
}

.mini-refuse {
  padding: 1px 7px;
  border-radius: 999px;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.25);
  color: #b91c1c;
  font-size: 11px;
  white-space: nowrap;
}

html[data-theme='dark'] .mini-refuse {
  color: #fca5a5;
}

.insp-action-code {
  display: block;
  padding: 6px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
  color: var(--ink-main);
}

.insp-actions {
  margin-top: auto;
  padding-top: 8px;
  display: grid;
  gap: 7px;
}

.insp-actions .btn {
  width: 100%;
  justify-content: center;
}

.skill-row:last-child td {
  border-bottom: 0;
}

.cell-identity {
  display: grid;
  gap: 3px;
}

.row-title-wrap {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.row-title {
  color: var(--ink-main);
  font-size: 13.5px;
  font-weight: 660;
}

.row-id {
  color: var(--ink-sub);
  font-size: 11px;
}

.cat-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font-size: 11.5px;
  font-weight: 560;
  white-space: nowrap;
}

.obj-cell-list, .fn-bind-cell, .triggers-cell, .row-actions {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}

.obj-mini {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  font-size: 11.5px;
  white-space: nowrap;
}

.mini-trigger {
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink-sub);
  font-size: 11px;
  white-space: nowrap;
}

.mini-more {
  font-size: 11px;
  color: var(--ink-sub);
}

.col-actions {
  text-align: right;
  white-space: nowrap;
}

.row-actions {
  justify-content: flex-end;
  gap: 8px;
}

.open-hint-btn {
  border: 0;
  padding: 2px 6px;
  border-radius: 5px;
  background: transparent;
  font-size: 12px;
  font-weight: 640;
  color: var(--accent);
  cursor: pointer;
}

.open-hint-btn:hover {
  background: var(--wash);
}

.card-del-btn {
  border: 0;
  padding: 2px 6px;
  border-radius: 5px;
  background: transparent;
  color: #b91c1c;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.card-del-btn:hover:enabled {
  background: rgba(239, 68, 68, 0.12);
}

.mode-tag {
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 11px;
  font-weight: 640;
  background: var(--wash);
  color: var(--accent);
  white-space: nowrap;
}

.mode-tag.aip_logic {
  color: #1d4ed8;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
}

html[data-theme='dark'] .mode-tag.aip_logic {
  color: #93c5fd;
  background: rgba(37, 99, 235, 0.2);
  border-color: rgba(96, 165, 250, 0.4);
}

.status-tag {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 620;
  white-space: nowrap;
}

.status-tag.ready {
  color: #059669;
  background: rgba(16, 185, 129, 0.12);
}

.status-tag.pending {
  color: #b45309;
  background: rgba(245, 158, 11, 0.14);
}

html[data-theme='dark'] .status-tag.ready {
  color: #34d399;
}

html[data-theme='dark'] .status-tag.pending {
  color: #fcd34d;
}

/* ── STAGE B: 2-Column Single-Skill Workbench ── */
.wb-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding: 12px 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
}

.wb-left, .wb-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.quick-jumper {
  height: 33px;
  min-width: 240px;
  max-width: 340px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-main);
  font: 640 13px inherit;
}

.console-two-col {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.05fr);
  gap: 20px;
  align-items: start;
}
@media (max-width: 1000px) {
  .console-two-col {
    grid-template-columns: minmax(0, 1fr);
  }
}
.console-left,
.console-right,
.runs-mini-list {
  display: grid;
  gap: 12px;
}
.workbench-split {
  margin-top: 14px;
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1.18fr) minmax(370px, 0.82fr);
  gap: 14px;
  align-items: start;
}

.detail-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.live-side-console {
  position: sticky;
  top: 12px;
}

.detail-head {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 12px;
}

.field-block input,
.field-block select,
.text-input,
.inline-add input {
  width: 100%;
  min-width: 0;
  height: 33px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px inherit;
}

.stage-section {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 12px;
}

.stage-section:last-child {
  border-bottom: 0;
}

.stage-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
}

.stage-num {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: var(--wash);
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
}

.stage-head strong {
  font-size: 13.5px;
  font-weight: 680;
}

.stage-meta {
  margin-left: auto;
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
}

.stage-meta.ok {
  color: #059669;
  border-color: rgba(16, 185, 129, 0.3);
  background: rgba(16, 185, 129, 0.1);
}

.policy-grid, .two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.three-col {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.policy-box, .param-row-card, .explicit-box {
  display: grid;
  gap: 8px;
  padding: 11px 13px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}

.policy-title {
  font-size: 12px;
  font-weight: 620;
  color: var(--ink-sub);
}

.chip-strip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11.5px;
  font-weight: 580;
}

.tag-chip.blue {
  background: var(--wash);
  color: var(--accent);
}

.tag-chip.amber {
  background: rgba(245, 158, 11, 0.14);
  color: #b45309;
}

.tag-chip.red {
  background: rgba(239, 68, 68, 0.12);
  color: #b91c1c;
}

html[data-theme='dark'] .tag-chip.amber {
  color: #fcd34d;
}

html[data-theme='dark'] .tag-chip.red {
  color: #fca5a5;
}

.chip-x {
  border: 0;
  padding: 0 2px;
  background: transparent;
  color: inherit;
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
}

.inline-add {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 6px;
}

.amb-inputs {
  display: grid;
  grid-template-columns: minmax(200px, 0.9fr) minmax(0, 1.3fr);
  gap: 8px;
}

.field-block {
  display: grid;
  gap: 5px;
  font-size: 12px;
  color: var(--ink-sub);
}

.param-table {
  display: grid;
  gap: 8px;
}

.param-row-top, .explicit-head, .tr-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.vt-port {
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--wash);
  color: var(--accent);
  font: 600 11.5px ui-monospace, monospace;
}

.code-editor {
  width: 100%;
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace;
  resize: vertical;
}

.text-action {
  border: 0;
  background: transparent;
  color: var(--accent);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.empty-receipt {
  padding: 16px;
  border-radius: 10px;
  border: 1px dashed var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12px;
}

.test-result-card {
  display: grid;
  gap: 10px;
  padding: 13px 15px;
  border-radius: 11px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}

.test-result-card.ok {
  border-color: rgba(16, 185, 129, 0.36);
}

.test-result-card.warn {
  border-color: rgba(245, 158, 11, 0.42);
}

.refusal-banner {
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid rgba(239, 68, 68, 0.38);
  background: rgba(239, 68, 68, 0.09);
  color: #b91c1c;
  font-size: 12px;
}

html[data-theme='dark'] .refusal-banner {
  color: #fca5a5;
}

.receipt-summary {
  display: grid;
  gap: 4px;
}

.receipt-summary p {
  font-size: 12.5px;
  color: var(--ink-sub);
}

.disamb-box, .proposal-box {
  display: grid;
  gap: 6px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid rgba(245, 158, 11, 0.38);
  background: rgba(245, 158, 11, 0.08);
}

.code-kv {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
  font-size: 11.5px;
  color: var(--ink-sub);
}

.test-result-card pre {
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.steps-trace {
  display: grid;
  gap: 6px;
}

.step-line, .run-row-card {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12px;
}

.run-row-card {
  display: grid;
  align-items: stretch;
}

.muted {
  color: var(--ink-sub);
  font-size: 12px;
}

/* Teleported Full-Viewport Centered Create Skill Modal */
.sk-modal-backdrop {
  --m-surface: #ffffff;
  --m-surface-2: #f8f9fd;
  --m-ink: #182234;
  --m-sub: #5a697e;
  --m-border: #dfe5ef;
  --m-accent: #225bda;
  position: fixed;
  inset: 0;
  z-index: 2400;
  padding: 20px;
  background: rgba(15, 23, 42, 0.48);
  display: grid;
  place-items: center;
  box-sizing: border-box;
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
}

:global(html[data-theme='dark']) .sk-modal-backdrop {
  --m-surface: #1b2433;
  --m-surface-2: #151d2a;
  --m-ink: #e6edf6;
  --m-sub: #9fb0c6;
  --m-border: #313e52;
  --m-accent: #7daeff;
}

.sk-modal-card {
  width: min(580px, 100%);
  padding: 20px 22px;
  border-radius: 14px;
  border: 1px solid var(--m-border);
  background: var(--m-surface);
  color: var(--m-ink);
  display: grid;
  gap: 13px;
  box-shadow: 0 22px 54px rgba(15, 23, 42, 0.26);
  box-sizing: border-box;
}

.sk-modal-two {
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  gap: 10px;
}

.sk-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.sk-modal-head h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
}

.sk-close-btn {
  width: 28px;
  height: 28px;
  border: 1px solid var(--m-border);
  border-radius: 7px;
  background: var(--m-surface-2);
  color: var(--m-sub);
  font-size: 16px;
  line-height: 1;
  cursor: pointer;
}

.sk-modal-sub {
  margin: 0;
  font-size: 12.5px;
  color: var(--m-sub);
}

.sk-modal-field {
  display: grid;
  gap: 5px;
  font-size: 12.5px;
}

.sk-modal-field span {
  color: var(--m-sub);
  font-weight: 580;
}

.sk-modal-field input,
.sk-modal-field select {
  width: 100%;
  min-width: 0;
  height: 36px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--m-border);
  background: var(--m-surface-2);
  color: var(--m-ink);
  font: 13px inherit;
  box-sizing: border-box;
}

.sk-auto-id {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px dashed var(--m-border);
  background: var(--m-surface-2);
  font-size: 12px;
  color: var(--m-sub);
}

.sk-auto-id code {
  color: var(--m-accent);
  font: 650 12px ui-monospace, SFMono-Regular, Consolas, monospace;
}

.sk-modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}

.sk-btn {
  padding: 7px 14px;
  border-radius: 8px;
  border: 1px solid var(--m-border);
  background: var(--m-surface);
  color: var(--m-ink);
  font: 600 12.5px/1.3 inherit;
  cursor: pointer;
}

.sk-btn.primary {
  background: #225bda;
  border-color: #225bda;
  color: #ffffff;
}

.sk-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

@media (max-width: 1180px) {
  .directory-layout,
  .workbench-split,
  .policy-grid,
  .two-col,
  .three-col,
  .amb-inputs,
  .sk-modal-two {
    grid-template-columns: minmax(0, 1fr);
  }
  .live-side-console {
    position: static;
  }
}

@media (max-width: 680px) {
  .hero-card,
  .detail-head,
  .stage-section {
    padding: 14px;
  }
  .wide-search,
  .quick-jumper {
    width: 100%;
    max-width: none;
  }
}
</style>
