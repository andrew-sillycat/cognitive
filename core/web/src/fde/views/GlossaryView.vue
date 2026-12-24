<template>
  <section class="glossary-page" aria-label="术语词典">
    <!-- Top Hero Governance & Filter Card (1:1 aligned with FunctionsView & JourneyDefinitionCatalogView) -->
    <div class="hero-card">
      <header class="bar">
        <div class="title-group">
          <h1>术语词典</h1>
          <span class="subtitle-chip">Glossary · 标准业务词条、同义词与编码码表</span>
          <span class="status-pill" :class="{ ok: totalTermCount > 0 }">
            <i class="status-dot" aria-hidden="true" />
            {{ totalTermCount }} 项标准词条 · {{ standardTermCount }} 项国标/行标 · {{ bindingRows.length }} 处字段已贯标
          </span>
        </div>

        <div class="bar-tools">
          <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyProperties', query: context }">属性目录 ↗</router-link>
          <router-link class="ghost-link" :to="{ name: 'CognitiveFunctions', query: context }">函数 ↗</router-link>
          <button type="button" class="btn" :disabled="loading" @click="reloadAll">
            {{ loading ? '读取中…' : '刷新' }}
          </button>

          <button
            v-if="activeTab === GlossaryTabEnum.Term"
            type="button"
            class="btn primary"
            @click="openTermModal()"
          >
            ＋ 新建词条
          </button>
          <template v-else-if="activeTab === GlossaryTabEnum.Dictionary">
            <button type="button" class="btn" @click="openImportModal">导入码表</button>
            <button type="button" class="btn primary" @click="openCreateDictModal">＋ 新建码表</button>
          </template>
          <router-link
            v-else
            class="btn primary"
            :to="{ name: 'CognitiveOntologyDesign', query: context }"
          >
            去本体设计绑定 ↗
          </router-link>
        </div>
      </header>

      <div class="filter-bar">
        <div class="mode-pills" role="group" aria-label="术语词典模块切换">
          <button
            type="button"
            :class="{ active: activeTab === GlossaryTabEnum.Term }"
            @click="selectTab(GlossaryTabEnum.Term)"
          >
            词条 Terms <small>{{ totalTermCount }}</small>
          </button>
          <button
            type="button"
            :class="{ active: activeTab === GlossaryTabEnum.Dictionary }"
            @click="selectTab(GlossaryTabEnum.Dictionary)"
          >
            码表字典 Dictionaries <small>{{ dictList.length }}</small>
          </button>
          <button
            type="button"
            :class="{ active: activeTab === GlossaryTabEnum.Compliance }"
            @click="selectTab(GlossaryTabEnum.Compliance)"
          >
            贯标追溯 Compliance <small>{{ bindingRows.length }}</small>
          </button>

          <template v-if="activeTab === GlossaryTabEnum.Term">
            <span class="sep" aria-hidden="true">|</span>
            <button
              type="button"
              :class="{ active: onlyStandardTerms }"
              :aria-pressed="onlyStandardTerms"
              @click="onlyStandardTerms = !onlyStandardTerms"
            >
              仅看国标/行标 <small>{{ standardTermCount }}</small>
            </button>
          </template>
        </div>

        <label class="search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input
            v-model="activeSearch"
            type="search"
            :aria-label="searchPlaceholder"
            :placeholder="searchPlaceholder"
          />
          <button v-if="hasActiveFilter" type="button" class="clear-btn" @click="clearCurrentFilters">
            清除
          </button>
        </label>
      </div>
    </div>

    <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
    <p v-if="noticeMsg" role="status" class="banner info">{{ noticeMsg }}</p>

    <!-- ── View 1: 词条 Terms（内聚同义词别名 + 国标编号 + 落标角标） ── -->
    <div v-show="activeTab === GlossaryTabEnum.Term" class="catalog-section">
      <div v-if="loading && !termRows.length" class="empty-box" role="status">正在读取标准业务词条与同义词…</div>
      <div v-else-if="!filteredTermRows.length" class="empty-box" role="status">
        <OntologyBadge resource="terminology" :size="34" />
        <strong>{{ termRows.length ? '没有匹配筛选条件的业务词条' : '当前工作区尚未定义业务词条' }}</strong>
        <span>
          {{
            termRows.length
              ? '请尝试更换搜索关键词或清除「仅看国标/行标」筛选。'
              : '点击右上角「＋ 新建词条」，统一沉淀标准释义、AI 问答同义词及国家/行业数据元编号。'
          }}
        </span>
        <button v-if="!termRows.length" type="button" class="btn primary" @click="openTermModal()">
          ＋ 新建第一个词条
        </button>
      </div>

      <article v-else class="detail-panel" aria-label="标准业务词条目录">
        <header class="section-bar">
          <div class="stage-head">
            <span class="stage-num">1</span>
            <strong>标准词条与同义词目录</strong>
            <span class="muted">同义词实时驱动 AI 问答口语消歧与源端采集列名归一；标准编号用于本体字段贯标审计</span>
          </div>
          <span class="stage-meta">共 {{ filteredTermRows.length }} 项</span>
        </header>

        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 18%">标准词</th>
                <th style="width: 21%">同义词 / 别名</th>
                <th style="width: 14%">标准编号</th>
                <th style="width: 25%">业务释义</th>
                <th style="width: 14%">口径与责任备注</th>
                <th class="ops-col">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in pagedTermRows" :key="row.id">
                <td>
                  <div class="term-cell">
                    <strong class="term-name">{{ row.term }}</strong>
                    <button
                      v-if="termBoundCount(row) > 0"
                      type="button"
                      class="status-tag ready clickable"
                      :title="`点击查看关联「${row.term}」的本体字段`"
                      @click="jumpToTermBindings(row.term)"
                    >
                      已落标 · {{ termBoundCount(row) }}
                    </button>
                  </div>
                </td>
                <td>
                  <div v-if="row.aliases.length" class="chip-wrap">
                    <span v-for="alias in row.aliases" :key="alias" class="alias-pill">{{ alias }}</span>
                  </div>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <code v-if="row.standard_code" class="vt-port">{{ row.standard_code }}</code>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <span class="prose-cell">{{ row.definition || '—' }}</span>
                </td>
                <td>
                  <span class="note-cell">{{ row.note || '—' }}</span>
                </td>
                <td class="ops-cell">
                  <button type="button" class="btn small" @click="openTermModal(row)">编辑</button>
                  <button type="button" class="btn small danger-text" @click="requestDeleteTerm(row)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <footer class="panel-foot">
          <ListPagination
            v-model:offset="termOffset"
            v-model:limit="termLimit"
            :total="filteredTermRows.length"
            count-suffix="条"
            page-size-label="每页"
          />
        </footer>
      </article>
    </div>

    <!-- ── View 2: 码表字典 Dictionaries（左卡右详 Master-Detail，与 FunctionsView 一致） ── -->
    <div v-show="activeTab === GlossaryTabEnum.Dictionary" class="workspace-grid">
      <aside class="catalog-rail" aria-label="编码码表目录">
        <div v-if="loading && !dictList.length" class="empty-card">正在读取码表目录…</div>
        <div v-else-if="!dictList.length" class="empty-card">
          <OntologyBadge resource="terminology" :size="32" />
          <strong>当前工作区尚未配置编码码表</strong>
          <p>支持查看随模型包发布的只读码表，或创建持久化工作区扩展码表供数据接入映射使用。</p>
          <button type="button" class="btn primary" @click="openCreateDictModal">＋ 新建码表</button>
        </div>

        <template v-else>
          <div v-if="modelPackDicts.length" class="rail-group-title">
            模型包内置 · 随版本只读 ({{ modelPackDicts.length }})
          </div>
          <button
            v-for="dict in modelPackDicts"
            :key="dict.key"
            type="button"
            class="fn-card"
            :class="{ active: selectedDictKey === dict.key }"
            @click="onSelectDict(dict.key)"
          >
            <div class="fc-top">
              <span class="mode-tag ontology_query">模型包内置 Pack</span>
              <span class="status-tag pending">只读 · {{ dict.entry_count }} 项</span>
            </div>
            <strong class="fc-name">{{ dict.alias || dict.key }}</strong>
            <code class="fc-id">{{ dict.key }}</code>
          </button>

          <div class="rail-group-title">
            工作区扩展 · 持久化可写 ({{ workspaceDicts.length }})
          </div>
          <div v-if="!workspaceDicts.length" class="empty-card compact">
            <span class="muted">暂无工作区扩展码表，点击右上角「＋ 新建码表」或「导入码表」创建。</span>
          </div>
          <button
            v-for="dict in workspaceDicts"
            :key="dict.key"
            type="button"
            class="fn-card"
            :class="{ active: selectedDictKey === dict.key }"
            @click="onSelectDict(dict.key)"
          >
            <div class="fc-top">
              <span class="mode-tag calculation">工作区扩展 Workspace</span>
              <span class="status-tag ready">可编辑 · {{ dict.entry_count }} 项</span>
            </div>
            <strong class="fc-name">{{ dict.alias || dict.key }}</strong>
            <code class="fc-id">{{ dict.key }}</code>
          </button>
        </template>
      </aside>

      <article v-if="selectedDictKey" class="detail-panel" aria-label="编码码表明细">
        <header class="detail-head">
          <div class="dh-top">
            <div class="dh-identity">
              <h2>{{ selectedDictLabel }}</h2>
              <code class="id-chip">{{ selectedDictKey }}</code>
              <span v-if="selectedDictReadOnly" class="mode-tag ontology_query">
                Model Pack · 模型包内置只读（通过 target_bindings.dict_ref 消费）
              </span>
              <span v-else class="status-tag ready">
                Workspace · Supabase 持久化可编辑
              </span>
            </div>

            <div v-if="!selectedDictReadOnly" class="dh-actions">
              <button type="button" class="btn small danger-text" @click="requestDeleteDictionary">
                删除码表
              </button>
              <button type="button" class="btn primary small" @click="openEntryModal()">
                ＋ 新增码值
              </button>
            </div>
          </div>
        </header>

        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 22%">源端编码 (Code)</th>
                <th style="width: 28%">标准显示值 (Label)</th>
                <th :style="{ width: selectedDictReadOnly ? '50%' : '36%' }">业务口径说明 (Meaning)</th>
                <th v-if="!selectedDictReadOnly" class="ops-col">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in pagedEntryRows" :key="row.code">
                <td><code class="key-chip">{{ row.code }}</code></td>
                <td><strong>{{ row.label }}</strong></td>
                <td><span class="note-cell">{{ row.meaning || '—' }}</span></td>
                <td v-if="!selectedDictReadOnly" class="ops-cell">
                  <button type="button" class="btn small" @click="openEntryModal(row)">编辑</button>
                  <button type="button" class="btn small danger-text" @click="requestDeleteEntry(row)">删除</button>
                </td>
              </tr>
              <tr v-if="!filteredEntryRows.length">
                <td :colspan="selectedDictReadOnly ? 3 : 4" class="empty-td">
                  {{ entrySearch.trim() ? '没有匹配的编码条目' : '当前码表暂无编码条目' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <footer class="panel-foot">
          <ListPagination
            v-model:offset="entryOffset"
            v-model:limit="entryLimit"
            :total="filteredEntryRows.length"
            count-suffix="条"
            page-size-label="每页"
          />
        </footer>
      </article>

      <div v-else class="empty-box" role="status">
        <OntologyBadge resource="terminology" :size="34" />
        <strong>请从左侧目录选择一张码表</strong>
        <span>查看源端编码到标准显示值的转义映射明细。</span>
      </div>
    </div>

    <!-- ── View 3: 贯标追溯 Compliance（与 JourneyDefinitionCatalogView 对象语义胶囊对齐） ── -->
    <div v-show="activeTab === GlossaryTabEnum.Compliance" class="catalog-section">
      <div v-if="!filteredBindingRows.length" class="empty-box" role="status">
        <OntologyBadge resource="interface" :size="34" />
        <strong>{{ bindingRows.length ? '没有匹配筛选条件的落标记录' : '当前本体尚未声明 term_ref 术语弱关联' }}</strong>
        <span>
          {{
            bindingRows.length
              ? '请尝试更换关键词或清除顶部搜索框。'
              : '可在「对象类型 / 结构体 / 接口类型」字段编辑中填写关联业务术语，实现零版本耦合的数据标准贯标追溯。'
          }}
        </span>
      </div>

      <article v-else class="detail-panel" aria-label="本体字段贯标追溯清单">
        <header class="section-bar">
          <div class="stage-head">
            <span class="stage-num">✓</span>
            <strong>本体字段 → 业务术语贯标追溯清单</strong>
            <span class="muted">静态类型与运行时边界断言由内置领域标量及 Validation 承载；术语仅负责语义对齐与国标审计</span>
          </div>
          <span class="stage-meta">共 {{ filteredBindingRows.length }} 处落标引用</span>
        </header>

        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 24%">业务术语 (term_ref)</th>
                <th style="width: 16%">标准编号</th>
                <th style="width: 28%">落标模型载体</th>
                <th style="width: 19%">属性 / 字段</th>
                <th style="width: 13%">静态类型</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(item, idx) in filteredBindingRows"
                :key="`${item.owner_kind}:${item.owner_key}:${item.field_key}:${idx}`"
              >
                <td>
                  <div class="term-cell row-inline">
                    <strong>{{ item.term || item.term_ref }}</strong>
                    <template v-if="!item.term_id">
                      <span class="status-tag pending">未登记词条</span>
                      <button
                        type="button"
                        class="btn small"
                        @click="prefillTermRegistration(item.term_ref)"
                      >
                        ＋ 补录词条
                      </button>
                    </template>
                  </div>
                </td>
                <td>
                  <code v-if="item.standard_code" class="vt-port">{{ item.standard_code }}</code>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <router-link
                    class="obj-chip"
                    :style="{ '--hue': objectTone(item.owner_key, ownerBadgeResource(item.owner_kind)) }"
                    :to="ownerRoute(item)"
                  >
                    <OntologyBadge
                      :kind="item.owner_key"
                      :resource="ownerBadgeResource(item.owner_kind)"
                      :size="16"
                    />
                    <span>{{ formatOwnerKind(item.owner_kind) }}: {{ item.owner_label || item.owner_key }}</span>
                    <code>{{ item.owner_key }}</code>
                  </router-link>
                </td>
                <td>
                  <div class="field-cell">
                    <span>{{ item.field_label || item.field_key }}</span>
                    <code class="key-chip">{{ item.field_key }}</code>
                  </div>
                </td>
                <td>
                  <code class="vt-port neutral">{{ item.field_type }}</code>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </article>
    </div>

    <!-- ── Modal 1: 新建 / 编辑业务词条（统一原生 modal-card 视觉语言） ── -->
    <dialog v-if="termModal.open" open class="modal-backdrop" aria-label="维护业务词条" @click.self="termModal.open = false">
      <form class="modal-card" @submit.prevent="submitTermModal">
        <h3>{{ termModal.id ? '编辑标准业务词条' : '新建标准业务词条' }}</h3>

        <div class="modal-two">
          <label class="modal-field">
            <span>标准词名称 *</span>
            <input
              ref="termNameInputRef"
              v-model="termModal.term"
              required
              placeholder="例如：统一社会信用代码"
              aria-label="标准词名称"
            />
          </label>
          <label class="modal-field">
            <span>国标/行标编号（选填 · {标准域}:{编号}）</span>
            <input
              v-model="termModal.standard_code"
              class="mono-input"
              placeholder="例如：GB:32100-2015"
              aria-label="标准编号"
            />
          </label>
        </div>

        <label class="modal-field">
          <span>同义词 / 别名（选填 · 多个别名用逗号分隔，自动剔除与标准词相同的自引用）</span>
          <input
            v-model="termModal.aliasesText"
            placeholder="例如：社会信用码，USCC，税号"
            aria-label="同义词别名"
          />
        </label>

        <label class="modal-field">
          <span>业务释义</span>
          <textarea
            v-model="termModal.definition"
            rows="2"
            placeholder="描述该业务概念的权威定义与适用范围…"
            aria-label="业务释义"
          />
        </label>

        <label class="modal-field">
          <span>口径与责任备注（选填）</span>
          <input
            v-model="termModal.note"
            placeholder="例如：工商营业执照 M01 主键核验 / 风控计量部维护"
            aria-label="口径与责任备注"
          />
        </label>

        <p v-if="termModal.error" role="alert" class="banner err">{{ termModal.error }}</p>

        <div class="modal-foot">
          <button type="button" class="btn" :disabled="termModal.saving" @click="termModal.open = false">取消</button>
          <button type="submit" class="btn primary" :disabled="termModal.saving">
            {{ termModal.saving ? '保存中…' : termModal.id ? '保存词条' : '创建词条' }}
          </button>
        </div>
      </form>
    </dialog>

    <!-- ── Modal 2: 新建工作区码表 ── -->
    <dialog v-if="dictModal.open" open class="modal-backdrop" aria-label="新建工作区码表" @click.self="dictModal.open = false">
      <form class="modal-card" @submit.prevent="submitCreateDictionary">
        <h3>新建工作区扩展码表</h3>

        <div class="modal-two">
          <label class="modal-field">
            <span>码表标识 (Key) *</span>
            <input
              v-model="dictModal.key"
              class="mono-input"
              required
              placeholder="字母开头，如 ownership_nature"
              aria-label="码表标识"
            />
          </label>
          <label class="modal-field">
            <span>码表中文名称 *</span>
            <input
              v-model="dictModal.alias"
              required
              placeholder="例如：企业所有制性质"
              aria-label="码表中文名称"
            />
          </label>
        </div>

        <p v-if="dictModal.error" role="alert" class="banner err">{{ dictModal.error }}</p>

        <div class="modal-foot">
          <button type="button" class="btn" :disabled="dictModal.saving" @click="dictModal.open = false">取消</button>
          <button type="submit" class="btn primary" :disabled="dictModal.saving">
            {{ dictModal.saving ? '创建中…' : '创建码表' }}
          </button>
        </div>
      </form>
    </dialog>

    <!-- ── Modal 3: 新增 / 编辑工作区码值 ── -->
    <dialog v-if="entryModal.open" open class="modal-backdrop" aria-label="维护码表编码" @click.self="entryModal.open = false">
      <form class="modal-card" @submit.prevent="submitEntryModal">
        <h3>{{ entryModal.editing ? `编辑码值 · ${selectedDictLabel}` : `新增码值 · ${selectedDictLabel}` }}</h3>

        <div class="modal-two">
          <label class="modal-field">
            <span>源端编码 (Code) *</span>
            <input
              v-model="entryModal.code"
              class="mono-input"
              required
              :disabled="entryModal.editing"
              placeholder="例如：state_owned"
              aria-label="源端编码"
            />
          </label>
          <label class="modal-field">
            <span>标准显示值 (Label) *</span>
            <input
              v-model="entryModal.label"
              required
              placeholder="例如：国有控股"
              aria-label="标准显示值"
            />
          </label>
        </div>

        <label class="modal-field">
          <span>业务口径说明（选填）</span>
          <input
            v-model="entryModal.meaning"
            placeholder="说明该编码对应的源系统取值口径…"
            aria-label="业务口径说明"
          />
        </label>

        <p v-if="entryModal.error" role="alert" class="banner err">{{ entryModal.error }}</p>

        <div class="modal-foot">
          <button type="button" class="btn" :disabled="entryModal.saving" @click="entryModal.open = false">取消</button>
          <button type="submit" class="btn primary" :disabled="entryModal.saving">
            {{ entryModal.saving ? '保存中…' : '保存码值' }}
          </button>
        </div>
      </form>
    </dialog>

    <!-- ── Modal 4: 导入工作区码表 ── -->
    <dialog v-if="importModal.open" open class="modal-backdrop" aria-label="导入工作区码表" @click.self="importModal.open = false">
      <form class="modal-card" @submit.prevent="submitImportModal">
        <h3>导入工作区扩展码表</h3>

        <label class="modal-field">
          <span>选择码表文件（支持 CSV `code,label,meaning` 或 JSON） *</span>
          <input
            type="file"
            accept=".csv,.json,.txt"
            class="file-input"
            aria-label="选择码表文件"
            @change="onFilePicked"
          />
        </label>

        <div class="modal-two">
          <label class="modal-field">
            <span>目标码表标识（CSV 必填，JSON 可选覆盖）</span>
            <input v-model="importModal.key" class="mono-input" placeholder="例如：credit_track" />
          </label>
          <label class="modal-field">
            <span>目标码表中文名称（选填）</span>
            <input v-model="importModal.alias" placeholder="例如：授信行业赛道" />
          </label>
        </div>

        <p v-if="importModal.error" role="alert" class="banner err">{{ importModal.error }}</p>

        <div class="modal-foot">
          <button type="button" class="btn" :disabled="importModal.saving" @click="importModal.open = false">取消</button>
          <button type="submit" class="btn primary" :disabled="importModal.saving || !importModal.file">
            {{ importModal.saving ? '导入中…' : '确认导入' }}
          </button>
        </div>
      </form>
    </dialog>

    <!-- ── Modal 5: 统一删除确认弹窗（不混用异色第三方弹窗） ── -->
    <dialog v-if="confirmModal.open" open class="modal-backdrop" aria-label="确认删除操作" @click.self="confirmModal.open = false">
      <div class="modal-card">
        <h3>{{ confirmModal.title }}</h3>
        <p class="confirm-desc">{{ confirmModal.message }}</p>
        <div class="modal-foot">
          <button type="button" class="btn" :disabled="confirmModal.busy" @click="confirmModal.open = false">取消</button>
          <button type="button" class="btn danger-solid" :disabled="confirmModal.busy" @click="runConfirmAction">
            {{ confirmModal.busy ? '删除中…' : '确认删除' }}
          </button>
        </div>
      </div>
    </dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  createGlossaryDictEntry,
  createGlossaryDictionary,
  createGlossaryTerm,
  deleteGlossaryDictEntry,
  deleteGlossaryDictionary,
  deleteGlossaryTerm,
  getGlossaryBindings,
  getGlossaryDictionaries,
  getGlossaryDictionaryEntries,
  getGlossaryStats,
  getGlossaryTerms,
  importGlossaryDictionary,
  updateGlossaryTerm,
  type DictEntryItem,
  type DictionaryDetailData,
  type DictionarySummaryItem,
  type GlossaryStatsData,
  type SourceTermItem,
  type TermBindingItem
} from '../api/glossary.api'
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { objectTone, type OntologyResourceKind } from '../composables/objectTone'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import { GlossaryTabEnum, ServiceStateEnum, type GlossaryTab, type ServiceResult } from '../types'

interface TermRow {
  id: string
  term: string
  aliases: string[]
  standard_code: string
  definition: string
  note: string
}

const route = useRoute()
const router = useRouter()
const resourceCounts = inject(resourceCountsKey, {})
const context = computed(() => workspaceQuery(route.query))

const loading = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')

const statsResult = ref<ServiceResult<GlossaryStatsData>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const termsResult = ref<ServiceResult<{ items: SourceTermItem[] }>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const dictionariesResult = ref<ServiceResult<{ items: DictionarySummaryItem[] }>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const dictEntriesResult = ref<ServiceResult<DictionaryDetailData>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const bindingsResult = ref<ServiceResult<{ items: TermBindingItem[] }>>({ state: ServiceStateEnum.Gap, data: null, message: '' })

const activeTab = ref<GlossaryTab>(GlossaryTabEnum.Term)
const selectedDictKey = ref('')
const termSearch = ref('')
const onlyStandardTerms = ref(false)
const entrySearch = ref('')
const bindingSearch = ref('')

const termRows = ref<TermRow[]>([])
const entryRows = ref<DictEntryItem[]>([])

const termOffset = ref(0)
const termLimit = ref(10)
const entryOffset = ref(0)
const entryLimit = ref(10)

// ── Unified Search & Filter Computed ─────────────────────────────────────────

const activeSearch = computed({
  get() {
    if (activeTab.value === GlossaryTabEnum.Dictionary) return entrySearch.value
    if (activeTab.value === GlossaryTabEnum.Compliance) return bindingSearch.value
    return termSearch.value
  },
  set(val: string) {
    if (activeTab.value === GlossaryTabEnum.Dictionary) entrySearch.value = val
    else if (activeTab.value === GlossaryTabEnum.Compliance) bindingSearch.value = val
    else termSearch.value = val
  }
})

const searchPlaceholder = computed(() => {
  if (activeTab.value === GlossaryTabEnum.Dictionary) return '搜索当前码表的源端编码或显示名称…'
  if (activeTab.value === GlossaryTabEnum.Compliance) return '搜索业务术语、标准编号、载体或字段标识…'
  return '搜索标准词、同义词别名、标准编号或释义…'
})

const hasActiveFilter = computed(() => {
  if (activeTab.value === GlossaryTabEnum.Dictionary) return Boolean(entrySearch.value.trim())
  if (activeTab.value === GlossaryTabEnum.Compliance) return Boolean(bindingSearch.value.trim())
  return Boolean(termSearch.value.trim() || onlyStandardTerms.value)
})

function clearCurrentFilters(): void {
  if (activeTab.value === GlossaryTabEnum.Dictionary) {
    entrySearch.value = ''
  } else if (activeTab.value === GlossaryTabEnum.Compliance) {
    bindingSearch.value = ''
  } else {
    termSearch.value = ''
    onlyStandardTerms.value = false
  }
}

const dictList = computed<DictionarySummaryItem[]>(() => dictionariesResult.value.data?.items ?? [])
const modelPackDicts = computed(() => dictList.value.filter(d => d.read_only || d.source === 'model_pack'))
const workspaceDicts = computed(() => dictList.value.filter(d => !d.read_only && d.source !== 'model_pack'))

const selectedDictMeta = computed(() => dictList.value.find(d => d.key === selectedDictKey.value))
const selectedDictLabel = computed(() => selectedDictMeta.value?.alias || dictEntriesResult.value.data?.alias || selectedDictKey.value)
const selectedDictReadOnly = computed(() => Boolean(selectedDictMeta.value?.read_only ?? dictEntriesResult.value.data?.read_only))

const bindingRows = computed<TermBindingItem[]>(() => bindingsResult.value.data?.items ?? [])
const totalTermCount = computed(() => statsResult.value.data?.terms ?? termRows.value.length)
const standardTermCount = computed(() => {
  if (termRows.value.length > 0) {
    return termRows.value.filter(r => Boolean(r.standard_code)).length
  }
  return statsResult.value.data?.standard_terms ?? 0
})

const boundCountMap = computed(() => {
  const counts = new Map<string, number>()
  for (const b of bindingRows.value) {
    if (b.term_id) counts.set(`id:${b.term_id}`, (counts.get(`id:${b.term_id}`) || 0) + 1)
    if (b.term) counts.set(`term:${b.term}`, (counts.get(`term:${b.term}`) || 0) + 1)
    if (b.term_ref && b.term_ref !== b.term) {
      counts.set(`term:${b.term_ref}`, (counts.get(`term:${b.term_ref}`) || 0) + 1)
    }
  }
  return counts
})

function termBoundCount(row: TermRow): number {
  return boundCountMap.value.get(`id:${row.id}`) || boundCountMap.value.get(`term:${row.term}`) || 0
}

const filteredTermRows = computed(() => {
  const q = termSearch.value.trim().toLowerCase()
  return termRows.value.filter(r => {
    if (onlyStandardTerms.value && !r.standard_code) return false
    if (!q) return true
    return (
      r.term.toLowerCase().includes(q) ||
      r.aliases.some(a => a.toLowerCase().includes(q)) ||
      r.standard_code.toLowerCase().includes(q) ||
      r.definition.toLowerCase().includes(q) ||
      r.note.toLowerCase().includes(q)
    )
  })
})

const pagedTermRows = computed(() =>
  filteredTermRows.value.slice(termOffset.value, termOffset.value + termLimit.value)
)

const filteredEntryRows = computed(() => {
  const q = entrySearch.value.trim().toLowerCase()
  if (!q) return entryRows.value
  return entryRows.value.filter(
    r =>
      r.code.toLowerCase().includes(q) ||
      r.label.toLowerCase().includes(q) ||
      (r.meaning || '').toLowerCase().includes(q)
  )
})

const pagedEntryRows = computed(() =>
  filteredEntryRows.value.slice(entryOffset.value, entryOffset.value + entryLimit.value)
)

const filteredBindingRows = computed(() => {
  const q = bindingSearch.value.trim().toLowerCase()
  if (!q) return bindingRows.value
  return bindingRows.value.filter(
    b =>
      (b.term || '').toLowerCase().includes(q) ||
      b.term_ref.toLowerCase().includes(q) ||
      (b.standard_code || '').toLowerCase().includes(q) ||
      b.owner_key.toLowerCase().includes(q) ||
      (b.owner_label || '').toLowerCase().includes(q) ||
      b.field_key.toLowerCase().includes(q) ||
      (b.field_label || '').toLowerCase().includes(q) ||
      b.field_type.toLowerCase().includes(q)
  )
})

// ── Route & Tab Sync (GCE-6) ─────────────────────────────────────────────────

function parseAliases(text: string): string[] {
  return text
    .split(/[，,、;]/)
    .map(s => s.trim())
    .filter(Boolean)
}

function syncTabFromRoute(): void {
  const raw = route.query.tab
  const qTab = typeof raw === 'string' ? raw.trim() : Array.isArray(raw) ? String(raw[0] || '').trim() : ''
  if (qTab === GlossaryTabEnum.Dictionary) {
    activeTab.value = GlossaryTabEnum.Dictionary
    return
  }
  if (qTab === GlossaryTabEnum.Compliance) {
    activeTab.value = GlossaryTabEnum.Compliance
    return
  }
  activeTab.value = GlossaryTabEnum.Term
  if (raw !== undefined && qTab !== GlossaryTabEnum.Term) {
    const nextQuery = { ...route.query }
    delete nextQuery.tab
    void router.replace({ query: nextQuery })
  }
}

function selectTab(tab: GlossaryTab): void {
  activeTab.value = tab
  errorMsg.value = ''
  noticeMsg.value = ''
  if (tab === GlossaryTabEnum.Compliance) {
    void loadBindings()
  } else if (tab === GlossaryTabEnum.Dictionary && !selectedDictKey.value) {
    const first = dictList.value[0]
    if (first) void onSelectDict(first.key)
  }
  const nextQuery = { ...route.query }
  if (tab === GlossaryTabEnum.Term) {
    delete nextQuery.tab
  } else {
    nextQuery.tab = tab
  }
  void router.replace({ query: nextQuery })
}

function jumpToTermBindings(termName: string): void {
  bindingSearch.value = termName
  selectTab(GlossaryTabEnum.Compliance)
}

function ownerBadgeResource(kind: string): OntologyResourceKind {
  if (kind === 'struct') return 'struct'
  if (kind === 'interface') return 'interface'
  return 'object'
}

function formatOwnerKind(kind: string): string {
  if (kind === 'entity') return '对象'
  if (kind === 'struct') return '结构体'
  if (kind === 'interface') return '接口'
  return kind
}

function ownerRoute(item: TermBindingItem) {
  const ctx = context.value
  if (item.owner_kind === 'struct') {
    return { name: 'CognitiveOntologyDesign', query: { ...ctx, category: 'struct', struct: item.owner_key } }
  }
  if (item.owner_kind === 'interface') {
    return { name: 'CognitiveOntologyInterfaces', query: { ...ctx, interface: item.owner_key } }
  }
  return { name: 'CognitiveOntologyDesign', query: { ...ctx, category: 'entity', copilotEntity: item.owner_key } }
}

// ── Term Modal & CRUD ────────────────────────────────────────────────────────

const termNameInputRef = ref<HTMLInputElement | null>(null)
const termModal = reactive({
  open: false,
  saving: false,
  error: '',
  id: '',
  term: '',
  aliasesText: '',
  standard_code: '',
  definition: '',
  note: ''
})

async function openTermModal(row?: TermRow, prefillName = ''): Promise<void> {
  termModal.error = ''
  termModal.saving = false
  if (row) {
    termModal.id = row.id
    termModal.term = row.term
    termModal.aliasesText = row.aliases.join('，')
    termModal.standard_code = row.standard_code
    termModal.definition = row.definition
    termModal.note = row.note
  } else {
    termModal.id = ''
    termModal.term = prefillName
    termModal.aliasesText = ''
    termModal.standard_code = ''
    termModal.definition = ''
    termModal.note = ''
  }
  termModal.open = true
  await nextTick()
  termNameInputRef.value?.focus()
}

async function prefillTermRegistration(termRef: string): Promise<void> {
  onlyStandardTerms.value = false
  termSearch.value = ''
  selectTab(GlossaryTabEnum.Term)
  await openTermModal(undefined, termRef)
}

async function submitTermModal(): Promise<void> {
  const term = termModal.term.trim()
  if (!term || termModal.saving) return
  termModal.saving = true
  termModal.error = ''
  const aliases = parseAliases(termModal.aliasesText)

  if (termModal.id) {
    const res = await updateGlossaryTerm(termModal.id, {
      term,
      aliases,
      standard_code: termModal.standard_code.trim(),
      definition: termModal.definition.trim(),
      note: termModal.note.trim()
    })
    termModal.saving = false
    if (res.state === ServiceStateEnum.Ready) {
      termModal.open = false
      noticeMsg.value = `词条「${term}」已保存更新。`
      await Promise.all([loadTerms(), loadStats(), loadBindings()])
    } else {
      termModal.error = res.message || '保存失败，请检查标准编号格式'
    }
    return
  }

  const res = await createGlossaryTerm({
    term,
    aliases,
    standard_code: termModal.standard_code.trim() || undefined,
    definition: termModal.definition.trim() || undefined,
    note: termModal.note.trim() || undefined
  })
  termModal.saving = false
  if (res.state === ServiceStateEnum.Ready) {
    termModal.open = false
    termOffset.value = 0
    noticeMsg.value = `词条「${term}」已创建。`
    await Promise.all([loadTerms(), loadStats(), loadBindings()])
  } else {
    termModal.error = res.message || '创建失败，请检查标准编号格式'
  }
}

// ── Confirm Delete Modal ─────────────────────────────────────────────────────

const confirmModal = reactive<{
  open: boolean
  busy: boolean
  title: string
  message: string
  onConfirm: (() => Promise<void>) | null
}>({
  open: false,
  busy: false,
  title: '',
  message: '',
  onConfirm: null
})

async function runConfirmAction(): Promise<void> {
  if (!confirmModal.onConfirm || confirmModal.busy) return
  confirmModal.busy = true
  try {
    await confirmModal.onConfirm()
    confirmModal.open = false
  } finally {
    confirmModal.busy = false
  }
}

function requestDeleteTerm(row: TermRow): void {
  const bound = termBoundCount(row)
  confirmModal.title = '删除标准业务词条'
  confirmModal.message =
    bound > 0
      ? `当前有 ${bound} 处本体字段通过 term_ref 关联「${row.term}」。删除后，这些字段在贯标追溯中将标记为“未登记词条”。确认永久删除该词条？`
      : `确认从词典中永久删除词条「${row.term}」？`
  confirmModal.onConfirm = async () => {
    const res = await deleteGlossaryTerm(row.id)
    if (res.state === ServiceStateEnum.Ready) {
      noticeMsg.value = `词条「${row.term}」已删除。`
      await Promise.all([loadTerms(), loadStats(), loadBindings()])
    } else {
      errorMsg.value = res.message || '删除词条失败'
    }
  }
  confirmModal.open = true
}

// ── Dictionary Modals & CRUD ─────────────────────────────────────────────────

const dictModal = reactive({
  open: false,
  saving: false,
  error: '',
  key: '',
  alias: ''
})

function openCreateDictModal(): void {
  dictModal.key = ''
  dictModal.alias = ''
  dictModal.error = ''
  dictModal.saving = false
  dictModal.open = true
}

async function submitCreateDictionary(): Promise<void> {
  const key = dictModal.key.trim()
  const alias = dictModal.alias.trim()
  if (!key || !alias || dictModal.saving) return
  dictModal.saving = true
  dictModal.error = ''
  const res = await createGlossaryDictionary({ key, alias })
  dictModal.saving = false
  if (res.state === ServiceStateEnum.Ready) {
    dictModal.open = false
    noticeMsg.value = `工作区码表「${alias} (${key})」已创建。`
    await Promise.all([loadDictionaries(), loadStats()])
    await onSelectDict(key)
  } else {
    dictModal.error = res.message || '创建码表失败'
  }
}

function requestDeleteDictionary(): void {
  if (!selectedDictKey.value || selectedDictReadOnly.value) return
  const key = selectedDictKey.value
  const label = selectedDictLabel.value
  confirmModal.title = '删除工作区扩展码表'
  confirmModal.message = `确认永久删除工作区码表「${label} (${key})」及其全部编码映射？`
  confirmModal.onConfirm = async () => {
    const res = await deleteGlossaryDictionary(key)
    if (res.state === ServiceStateEnum.Ready) {
      noticeMsg.value = `工作区码表「${label}」已删除。`
      selectedDictKey.value = ''
      entryRows.value = []
      await Promise.all([loadDictionaries(), loadStats()])
      const first = dictList.value[0]
      if (first) await onSelectDict(first.key)
    } else {
      errorMsg.value = res.message || '删除码表失败'
    }
  }
  confirmModal.open = true
}

const entryModal = reactive({
  open: false,
  saving: false,
  editing: false,
  error: '',
  code: '',
  label: '',
  meaning: ''
})

function openEntryModal(row?: DictEntryItem): void {
  if (selectedDictReadOnly.value) return
  entryModal.error = ''
  entryModal.saving = false
  if (row) {
    entryModal.editing = true
    entryModal.code = row.code
    entryModal.label = row.label
    entryModal.meaning = row.meaning ?? ''
  } else {
    entryModal.editing = false
    entryModal.code = ''
    entryModal.label = ''
    entryModal.meaning = ''
  }
  entryModal.open = true
}

async function submitEntryModal(): Promise<void> {
  if (!selectedDictKey.value || selectedDictReadOnly.value || entryModal.saving) return
  const code = entryModal.code.trim()
  const label = entryModal.label.trim()
  if (!code || !label) return
  entryModal.saving = true
  entryModal.error = ''
  const res = await createGlossaryDictEntry(selectedDictKey.value, {
    code,
    label,
    meaning: entryModal.meaning.trim() || undefined
  })
  entryModal.saving = false
  if (res.state === ServiceStateEnum.Ready) {
    entryModal.open = false
    noticeMsg.value = `码值「${code} → ${label}」已保存。`
    await Promise.all([onSelectDict(selectedDictKey.value), loadDictionaries()])
  } else {
    entryModal.error = res.message || '保存码值失败'
  }
}

function requestDeleteEntry(row: DictEntryItem): void {
  if (!selectedDictKey.value || selectedDictReadOnly.value) return
  const dictKey = selectedDictKey.value
  confirmModal.title = '删除编码条目'
  confirmModal.message = `确认从码表「${selectedDictLabel.value}」中永久删除编码「${row.code} (${row.label})」？`
  confirmModal.onConfirm = async () => {
    const res = await deleteGlossaryDictEntry(dictKey, row.code)
    if (res.state === ServiceStateEnum.Ready) {
      noticeMsg.value = `编码「${row.code}」已删除。`
      await Promise.all([onSelectDict(dictKey), loadDictionaries()])
    } else {
      errorMsg.value = res.message || '删除码值失败'
    }
  }
  confirmModal.open = true
}

const importModal = reactive<{
  open: boolean
  saving: boolean
  error: string
  file: File | null
  key: string
  alias: string
}>({
  open: false,
  saving: false,
  error: '',
  file: null,
  key: '',
  alias: ''
})

function openImportModal(): void {
  importModal.file = null
  importModal.key = ''
  importModal.alias = ''
  importModal.error = ''
  importModal.saving = false
  importModal.open = true
}

function onFilePicked(e: Event): void {
  const input = e.target as HTMLInputElement
  importModal.file = input.files?.[0] ?? null
}

async function submitImportModal(): Promise<void> {
  if (!importModal.file || importModal.saving) return
  importModal.saving = true
  importModal.error = ''
  const res = await importGlossaryDictionary(
    importModal.file,
    importModal.key.trim() || undefined,
    importModal.alias.trim() || undefined
  )
  importModal.saving = false
  if (res.state === ServiceStateEnum.Ready) {
    importModal.open = false
    noticeMsg.value = '工作区码表导入成功。'
    await Promise.all([loadDictionaries(), loadStats()])
    const firstKey = res.data?.items?.[0]?.key
    if (firstKey) await onSelectDict(firstKey)
  } else {
    importModal.error = res.message || '导入码表失败'
  }
}

// ── Data Loaders ─────────────────────────────────────────────────────────────

async function loadStats(): Promise<void> {
  const res = await getGlossaryStats()
  statsResult.value = res
  if (res.state === ServiceStateEnum.Ready && res.data) {
    resourceCounts.glossary = res.data.terms
  }
}

let termRequestID = 0
async function loadTerms(): Promise<void> {
  const requestID = ++termRequestID
  const res = await getGlossaryTerms({
    scope: typeof route.query.scope === 'string' ? route.query.scope : undefined,
    workspace_id: typeof route.query.workspace_id === 'string' ? route.query.workspace_id : undefined
  })
  if (requestID !== termRequestID) return
  termsResult.value = res
  if (res.state === ServiceStateEnum.Ready && res.data) {
    termRows.value = res.data.items.map(item => ({
      id: item.id,
      term: item.term,
      aliases: Array.isArray(item.aliases) ? item.aliases : [],
      standard_code: item.standard_code ?? '',
      definition: item.definition ?? '',
      note: item.note ?? ''
    }))
    resourceCounts.glossary = termRows.value.length
  } else {
    termRows.value = []
    if (res.state === ServiceStateEnum.Error) errorMsg.value = res.message
  }
}

async function loadDictionaries(): Promise<void> {
  const res = await getGlossaryDictionaries()
  dictionariesResult.value = res
  if (res.state === ServiceStateEnum.Ready && res.data) {
    const items = res.data.items
    if (!items.length) {
      selectedDictKey.value = ''
      entryRows.value = []
      return
    }
    if (!selectedDictKey.value || !items.some(d => d.key === selectedDictKey.value)) {
      const first = items[0]
      if (first) await onSelectDict(first.key)
    }
  }
}

async function onSelectDict(key: string): Promise<void> {
  selectedDictKey.value = key
  entryOffset.value = 0
  const res = await getGlossaryDictionaryEntries(key)
  dictEntriesResult.value = res
  if (res.state === ServiceStateEnum.Ready && res.data) {
    entryRows.value = res.data.entries.map(item => ({
      code: item.code,
      label: item.label,
      meaning: item.meaning ?? ''
    }))
  } else {
    entryRows.value = []
  }
}

async function loadBindings(): Promise<void> {
  bindingsResult.value = await getGlossaryBindings()
}

async function reloadAll(): Promise<void> {
  loading.value = true
  errorMsg.value = ''
  noticeMsg.value = ''
  try {
    await Promise.all([loadStats(), loadTerms(), loadBindings(), loadDictionaries()])
  } finally {
    loading.value = false
  }
}

watch(
  () => [route.query.scope, route.query.workspace_id],
  () => {
    termOffset.value = 0
    void loadTerms()
  }
)
watch(() => route.query.tab, syncTabFromRoute)
watch([termSearch, onlyStandardTerms], () => {
  termOffset.value = 0
})
watch(entrySearch, () => {
  entryOffset.value = 0
})

onMounted(() => {
  syncTabFromRoute()
  void reloadAll()
})
</script>

<style scoped>
/* 1:1 Shared Design Tokens with FunctionsView.vue & JourneyDefinitionCatalogView.vue */
.glossary-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --danger: #dc2626;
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

html[data-theme='dark'] .glossary-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
  --danger: #f87171;
}

* {
  box-sizing: border-box;
}
h1,
h2,
h3,
strong {
  color: var(--ink-main);
}
h1,
h2,
h3,
p {
  margin: 0;
}
code {
  font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace;
}

/* ── Top Hero Governance & Filter Card ── */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}

.bar,
.title-group,
.bar-tools,
.filter-bar {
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

/* ── Buttons & Links ── */
.btn,
.ghost-link {
  display: inline-flex;
  align-items: center;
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
.btn:hover:enabled,
.ghost-link:hover {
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
html[data-theme='dark'] .btn.primary {
  color: #0f172a;
}
.btn.danger-solid {
  background: var(--danger);
  border-color: var(--danger);
  color: #ffffff;
}
.btn.small {
  padding: 4px 10px;
  font-size: 12px;
  border-radius: 7px;
}
.btn:disabled {
  opacity: 0.52;
  cursor: not-allowed;
}
.danger-text {
  color: var(--danger);
}
.btn.danger-text:hover:enabled {
  border-color: var(--danger);
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 10%, var(--surface));
}
.clear-btn {
  border: 0;
  background: none;
  color: var(--accent);
  cursor: pointer;
  font: 600 12px/1 inherit;
}

/* ── Mode Pills & Search ── */
.mode-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.mode-pills button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 11px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.mode-pills button small {
  font-size: 11px;
  opacity: 0.85;
}
.mode-pills button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}
.sep {
  color: var(--border);
  padding: 0 3px;
}

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(340px, 100%);
  height: 35px;
  padding: 0 11px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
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

/* ── Banners & Empty States ── */
.banner {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 12.5px;
}
.banner.err {
  color: var(--danger);
  border-color: color-mix(in srgb, var(--danger) 35%, var(--border));
}
.banner.info {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
}

.catalog-section {
  margin-top: 14px;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.empty-box {
  margin-top: 14px;
  flex: 1;
  align-content: center;
  padding: 32px 18px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  display: grid;
  justify-items: center;
  text-align: center;
  gap: 9px;
  color: var(--ink-sub);
}
.empty-box strong {
  color: var(--ink-main);
  font-size: 14.5px;
}

/* ── Master-Detail Workspace (Dictionaries) ── */
.workspace-grid {
  margin-top: 14px;
  flex: 1;
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  align-items: stretch;
  gap: 16px;
}
.catalog-rail {
  display: grid;
  gap: 9px;
  min-width: 0;
}
.rail-group-title {
  padding: 4px 4px 0;
  font-size: 11.5px;
  font-weight: 640;
  color: var(--ink-sub);
}
.empty-card {
  display: grid;
  justify-items: start;
  gap: 10px;
  padding: 18px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
}
.empty-card.compact {
  padding: 13px 15px;
}
.empty-card strong {
  color: var(--ink-main);
}

.fn-card {
  display: grid;
  gap: 5px;
  width: 100%;
  padding: 13px 15px;
  text-align: left;
  border: 1.5px solid var(--border);
  border-radius: 13px;
  background: var(--surface);
  color: var(--ink-main);
  font: inherit;
  cursor: pointer;
}
.fn-card:hover {
  border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
}
.fn-card.active {
  border-color: var(--accent);
  box-shadow: 0 6px 18px rgba(34, 91, 218, 0.09);
}
.fc-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}
.fc-name {
  font-size: 14px;
  font-weight: 680;
  margin-top: 2px;
}
.fc-id {
  color: var(--ink-sub);
  font-size: 11px;
}

/* ── Shared Semantic Tags & Chips ── */
.mode-tag {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 630;
  background: var(--wash);
  color: var(--accent);
}
.mode-tag.ontology_query {
  color: #6d28d9;
  background: rgba(124, 58, 237, 0.11);
}
html[data-theme='dark'] .mode-tag.ontology_query {
  color: #c4b5fd;
}

.status-tag {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 620;
  border: 1px solid transparent;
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
.status-tag.clickable {
  cursor: pointer;
}
.status-tag.clickable:hover {
  border-color: currentColor;
}

.vt-port {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--wash);
  color: var(--accent);
  font: 600 11.5px ui-monospace, SFMono-Regular, Consolas, monospace;
  white-space: nowrap;
}
.vt-port.neutral {
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink-main);
}

.id-chip,
.key-chip {
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
}

.alias-pill {
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font-size: 12px;
}

.obj-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--hue, var(--accent)) 28%, var(--border));
  background: color-mix(in srgb, var(--hue, var(--accent)) 10%, var(--surface));
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12px;
  font-weight: 580;
}
.obj-chip code {
  font-size: 10.5px;
  color: var(--ink-sub);
}
.obj-chip:hover {
  border-color: var(--hue, var(--accent));
}

/* ── Detail Panel & Tables ── */
.detail-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.03);
  min-width: 0;
  overflow: hidden;
}

.detail-head {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
}
.dh-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}
.dh-identity,
.dh-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 10px;
}
.dh-identity h2 {
  font-size: 18px;
  font-weight: 720;
}

.section-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 14px 20px;
  border-bottom: 1px solid var(--border);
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
  font-size: 14px;
  font-weight: 680;
}
.stage-meta {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
}

.table-scroll {
  width: 100%;
  overflow-x: auto;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.data-table th {
  text-align: left;
  padding: 10px 16px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12px;
  font-weight: 600;
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.data-table td {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.data-table tbody tr:last-child td {
  border-bottom: 0;
}
.data-table tbody tr:hover td {
  background: color-mix(in srgb, var(--accent) 3%, var(--surface));
}

.ops-col {
  width: 136px;
  min-width: 132px;
  text-align: right !important;
}
.ops-cell {
  text-align: right;
  white-space: nowrap;
}
.ops-cell > * + * {
  margin-left: 6px;
}

.term-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 5px;
}
.term-cell.row-inline {
  flex-direction: row;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}
.term-name {
  font-size: 13.5px;
  font-weight: 680;
  color: var(--ink-main);
}
.chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.field-cell {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.prose-cell {
  color: var(--ink-main);
  line-height: 1.55;
}
.note-cell,
.muted {
  color: var(--ink-sub);
  font-size: 12px;
  line-height: 1.5;
}
.empty-td {
  padding: 28px 16px !important;
  text-align: center;
  color: var(--ink-sub);
}

.panel-foot {
  padding: 10px 16px;
  border-top: 1px solid var(--border);
  background: var(--surface);
}

/* ── Modals (1:1 aligned with FunctionsView modal-card) ── */
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 16px;
  border: 0;
  background: rgba(15, 23, 42, 0.45);
  display: grid;
  place-items: center;
}
.modal-card {
  width: min(560px, 100%);
  padding: 20px 22px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  display: grid;
  gap: 13px;
  box-shadow: 0 20px 50px rgba(15, 23, 42, 0.24);
}
.modal-card h3 {
  font-size: 16.5px;
  font-weight: 710;
}
.confirm-desc {
  color: var(--ink-sub);
  font-size: 13px;
  line-height: 1.6;
}
.modal-field {
  display: grid;
  gap: 5px;
  font-size: 12.5px;
}
.modal-field span {
  color: var(--ink-sub);
  font-weight: 560;
}
.modal-field input,
.modal-field textarea {
  width: 100%;
  min-width: 0;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font: 12.5px/1.45 inherit;
  outline: none;
}
.modal-field input {
  height: 34px;
  padding: 0 10px;
}
.modal-field input:focus,
.modal-field textarea:focus {
  border-color: var(--accent);
  background: var(--surface);
}
.modal-field input.mono-input {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}
.modal-field input.file-input {
  height: auto;
  padding: 6px 8px;
}
.modal-two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}

@media (max-width: 1120px) {
  .workspace-grid,
  .modal-two {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 680px) {
  .hero-card,
  .detail-head,
  .section-bar {
    padding: 14px;
  }
  .search {
    width: 100%;
  }
}
</style>
