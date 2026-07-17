<template>
  <section class="glossary-page">
    <!-- 页头 -->
    <div class="page-head">
      <div class="page-head-text">
        <h1 class="page-title">{{ t('cognitive.glossary.title') }}</h1>
        <p class="page-sub">{{ t('cognitive.glossary.subtitle') }}</p>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        :class="['tab', { active: activeTab === tab.key }]"
        type="button"
        @click="activeTab = tab.key">
        {{ t(tab.label) }}
      </button>
    </div>

    <!-- ── 总览 ── -->
    <div v-show="activeTab === GlossaryTabEnum.Overview" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.overviewTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.overviewSubtitle') }}</p>
        </div>
      </div>

      <BackendGapState
        v-if="statsResult.state !== BackendStateEnum.Ready"
        :state="statsResult.state"
        :message="statsResult.message"
        @retry="loadStats" />
      <template v-else-if="statsResult.data">
        <div class="ov-grid">
          <article class="ov-card" @click="activeTab = GlossaryTabEnum.Term">
            <div class="ov-num">{{ statsResult.data.defined }}</div>
            <div class="ov-label">{{ t('cognitive.glossary.cardDefinedLabel') }}</div>
            <div class="ov-sub">{{ statsResult.data.terms }} {{ t('cognitive.glossary.totalCountSuffix') }}{{ statsResult.data.terms - statsResult.data.defined > 0 ? `，剩 ${statsResult.data.terms - statsResult.data.defined} 待补` : '' }}</div>
          </article>
          <article class="ov-card" @click="activeTab = GlossaryTabEnum.Dictionary">
            <div class="ov-num">{{ statsResult.data.dictionaries }}</div>
            <div class="ov-label">{{ t('cognitive.glossary.cardDictLabel') }}</div>
            <div class="ov-sub">行政区划码等编码字典，采集时取值</div>
          </article>
          <article class="ov-card" @click="activeTab = GlossaryTabEnum.Domain">
            <div class="ov-num">{{ statsResult.data.categories }}</div>
            <div class="ov-label">{{ t('cognitive.glossary.cardDomainLabel') }}</div>
            <div class="ov-sub">客户域 / 组织域 / 督办域等标签树</div>
          </article>
        </div>
        <div class="ov-todo">
          <article class="ov-todo-card" @click="activeTab = GlossaryTabEnum.Term">
            <div class="ot-head">{{ t('cognitive.glossary.todoDefTitle') }} · {{ statsResult.data.pending_define }}</div>
            <div class="ot-body">
              <span class="ot-link">{{ t('cognitive.glossary.todoDefLink') }}</span>
            </div>
          </article>
          <article class="ov-todo-card" @click="activeTab = GlossaryTabEnum.Synonym">
            <div class="ot-head">{{ t('cognitive.glossary.todoMergeTitle') }} · {{ statsResult.data.pending_merge }}</div>
            <div class="ot-body">
              <span class="ot-link">{{ t('cognitive.glossary.todoMergeLink') }}</span>
            </div>
          </article>
        </div>
      </template>

      <div class="footer-note">
        <b>{{ t('cognitive.glossary.boundaryLabel') }}</b>{{ t('cognitive.glossary.boundaryNote') }}
      </div>
    </div>

    <!-- ── 词条 ── -->
    <div v-show="activeTab === GlossaryTabEnum.Term" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.termPaneTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.termPaneSubtitle') }}</p>
        </div>
      </div>
      <section class="panel">
        <div class="panel-head-row">
          <span>{{ t('cognitive.glossary.termPaneTitle') }}</span>
          <span class="panel-count">{{ termRows.length }} {{ t('cognitive.glossary.totalCountSuffix') }}</span>
        </div>
        <div class="panel-body">
          <input v-model="termSearch" class="g-search" :placeholder="`🔍 ${t('cognitive.glossary.searchTerms')}`">
          <BackendGapState
            v-if="termsResult.state === BackendStateEnum.Error"
            :state="termsResult.state"
            :message="termsResult.message"
            @retry="loadTerms" />
          <table v-else class="edit-table">
            <thead>
              <tr>
                <th style="width:28%">{{ t('cognitive.glossary.colTerm') }}</th>
                <th style="width:42%">{{ t('cognitive.glossary.colDefinition') }}</th>
                <th style="width:22%">{{ t('cognitive.glossary.colNote') }}</th>
                <th style="width:8%;text-align:right">{{ t('cognitive.glossary.colOps') }}</th>
              </tr>
            </thead>
            <tbody>
              <!-- 顶部新建行 -->
              <tr class="new-row">
                <td><input v-model="newTerm.term" class="cell-input" :disabled="creatingTerm" :placeholder="t('cognitive.glossary.newTermPlaceholder')" @keydown.enter="commitNewTerm"></td>
                <td><input v-model="newTerm.definition" class="cell-input" :disabled="creatingTerm" :placeholder="t('cognitive.glossary.newDefPlaceholder')" @keydown.enter="commitNewTerm"></td>
                <td><input v-model="newTerm.note" class="cell-input" :disabled="creatingTerm" :placeholder="t('cognitive.glossary.newNotePlaceholder')" @keydown.enter="commitNewTerm"></td>
                <td></td>
              </tr>
              <tr v-for="row in pagedTermRows" :key="row.id" :class="['data-row', { editing: row.editing }]">
                <td>
                  <div v-if="!row.editing" class="cell-text"><b>{{ row.term }}</b></div>
                  <input v-else v-model="row.term" class="cell-input">
                </td>
                <td>
                  <div v-if="!row.editing" class="cell-text">{{ row.definition }}</div>
                  <input v-else v-model="row.definition" class="cell-input">
                </td>
                <td>
                  <div v-if="!row.editing" class="cell-text cell-note">{{ row.note }}</div>
                  <input v-else v-model="row.note" class="cell-input">
                </td>
                <td class="ops">
                  <button class="op-btn" :title="row.editing ? t('cognitive.glossary.opsSave') : t('cognitive.glossary.opsEdit')" @click="toggleEditTerm(row)">{{ row.editing ? '✓' : '✎' }}</button>
                  <button class="op-btn del" :title="t('cognitive.glossary.opsDelete')" @click="deleteTerm(row)">✕</button>
                </td>
              </tr>
              <tr v-if="!filteredTermRows.length">
                <td colspan="4" class="empty-row">{{ t('cognitive.glossary.empty') }}</td>
              </tr>
            </tbody>
          </table>
          <ListPagination
            v-model:offset="termOffset"
            v-model:limit="termLimit"
            :total="filteredTermRows.length"
            :count-suffix="t('cognitive.glossary.totalCountSuffix')"
            :page-size-label="t('cognitive.glossary.pageSize')" />
        </div>
      </section>
    </div>

    <!-- ── 同义词 ── -->
    <div v-show="activeTab === GlossaryTabEnum.Synonym" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.synonymPaneTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.synonymPaneSubtitle') }}</p>
        </div>
      </div>
      <section class="panel">
        <div class="panel-head-row">
          <span>{{ t('cognitive.glossary.synonymPaneTitle') }}</span>
          <span class="panel-count">{{ synRows.length }} {{ t('cognitive.glossary.synCountSuffix') }}</span>
        </div>
        <div class="panel-body">
          <input v-model="synSearch" class="g-search" :placeholder="`🔍 ${t('cognitive.glossary.searchSynonyms')}`">
          <BackendGapState
            v-if="synonymsResult.state === BackendStateEnum.Error"
            :state="synonymsResult.state"
            :message="synonymsResult.message"
            @retry="loadSynonyms" />
          <table v-else class="edit-table">
            <thead>
              <tr>
                <th style="width:30%">{{ t('cognitive.glossary.colStdWord') }}</th>
                <th style="width:62%">{{ t('cognitive.glossary.colAliases') }}</th>
                <th style="width:8%;text-align:right">{{ t('cognitive.glossary.colOps') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr class="new-row">
                <td><input v-model="newSyn.term" class="cell-input" :placeholder="t('cognitive.glossary.newStdPlaceholder')" @keydown.enter="commitNewSyn"></td>
                <td><input v-model="newSyn.aliases" class="cell-input" :placeholder="t('cognitive.glossary.newAliasPlaceholder')" @keydown.enter="commitNewSyn"></td>
                <td></td>
              </tr>
              <tr v-for="row in pagedSynRows" :key="row.id" :class="['data-row', { editing: row.editing }]">
                <td>
                  <div v-if="!row.editing" class="cell-text syn-std">{{ row.term }}</div>
                  <input v-else v-model="row.term" class="cell-input">
                </td>
                <td>
                  <div v-if="!row.editing" class="chip-cell">
                    <span class="syn-arrow">=</span>
                    <span v-for="alias in parseAliases(row.aliases)" :key="alias" class="chip alias">{{ alias }}</span>
                    <span v-if="!parseAliases(row.aliases).length" class="syn-empty">无别名</span>
                  </div>
                  <input v-else v-model="row.aliases" class="cell-input">
                </td>
                <td class="ops">
                  <button class="op-btn" :title="row.editing ? t('cognitive.glossary.opsSave') : t('cognitive.glossary.opsEdit')" @click="toggleEditSyn(row)">{{ row.editing ? '✓' : '✎' }}</button>
                  <button class="op-btn del" :title="t('cognitive.glossary.opsDelete')" @click="deleteSyn(row)">✕</button>
                </td>
              </tr>
              <tr v-if="!filteredSynRows.length">
                <td colspan="3" class="empty-row">{{ t('cognitive.glossary.empty') }}</td>
              </tr>
            </tbody>
          </table>
          <ListPagination
            v-model:offset="synOffset"
            v-model:limit="synLimit"
            :total="filteredSynRows.length"
            :count-suffix="t('cognitive.glossary.synCountSuffix')"
            :page-size-label="t('cognitive.glossary.pageSize')" />
        </div>
      </section>
    </div>

    <!-- ── 字典 ── -->
    <div v-show="activeTab === GlossaryTabEnum.Dictionary" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.dictPaneTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.dictPaneSubtitle') }}</p>
        </div>
        <div class="head-actions">
          <button class="g-btn" type="button" @click="onImportDictionary">{{ t('cognitive.glossary.importDictionary') }}</button>
        </div>
      </div>
      <div class="layout dict-layout">
        <aside class="panel">
          <div class="panel-head">{{ t('cognitive.glossary.panelDicts') }}</div>
          <div class="panel-body">
            <BackendGapState
              v-if="dictionariesResult.state === BackendStateEnum.Error"
              :state="dictionariesResult.state"
              :message="dictionariesResult.message"
              @retry="loadDictionaries" />
            <div v-else-if="!dictList.length" class="empty-hint">{{ t('cognitive.glossary.empty') }}</div>
            <div v-else class="cat-list">
              <div
                v-for="dict in dictList"
                :key="dict.key"
                :class="['cat-node', { active: selectedDictKey === dict.key }]"
                @click="onSelectDict(dict.key)">
                <span class="cat-node-label">{{ dict.alias || dict.key }}</span>
                <span class="cnt">{{ dict.entry_count }}</span>
              </div>
            </div>
          </div>
        </aside>
        <section class="panel">
          <div class="panel-head-row">
            <span>{{ selectedDictLabel }} · {{ t('cognitive.glossary.panelDictEntries') }}</span>
            <span class="panel-count">{{ entryRows.length }} {{ t('cognitive.glossary.totalCountSuffix') }}</span>
          </div>
          <div class="panel-body">
            <template v-if="!selectedDictKey">
              <div class="empty-hint">{{ t('cognitive.glossary.dictEntriesGap') }}</div>
            </template>
            <template v-else>
              <input v-model="entrySearch" class="g-search" :placeholder="`🔍 ${t('cognitive.glossary.searchEntries')}`">
              <BackendGapState
                v-if="dictEntriesResult.state === BackendStateEnum.Error"
                :state="dictEntriesResult.state"
                :message="dictEntriesResult.message" />
              <table v-else class="edit-table">
                <thead>
                  <tr>
                    <th style="width:20%">{{ t('cognitive.glossary.colCode') }}</th>
                    <th style="width:25%">{{ t('cognitive.glossary.colLabel') }}</th>
                    <th style="width:47%">{{ t('cognitive.glossary.colMeaning') }}</th>
                    <th style="width:8%;text-align:right">{{ t('cognitive.glossary.colOps') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr class="new-row">
                    <td><input v-model="newEntry.code" class="cell-input code-input" :disabled="creatingEntry" :placeholder="t('cognitive.glossary.newCodePlaceholder')" @keydown.enter="commitNewEntry"></td>
                    <td><input v-model="newEntry.label" class="cell-input" :disabled="creatingEntry" :placeholder="t('cognitive.glossary.newLabelPlaceholder')" @keydown.enter="commitNewEntry"></td>
                    <td><input v-model="newEntry.meaning" class="cell-input" :disabled="creatingEntry" :placeholder="t('cognitive.glossary.newMeaningPlaceholder')" @keydown.enter="commitNewEntry"></td>
                    <td></td>
                  </tr>
                  <tr v-for="row in pagedEntryRows" :key="row.id" :class="['data-row', { editing: row.editing }]">
                    <td>
                      <div v-if="!row.editing" class="cell-text cell-code">{{ row.code }}</div>
                      <input v-else v-model="row.code" class="cell-input code-input">
                    </td>
                    <td>
                      <div v-if="!row.editing" class="cell-text">{{ row.label }}</div>
                      <input v-else v-model="row.label" class="cell-input">
                    </td>
                    <td>
                      <div v-if="!row.editing" class="cell-text">{{ row.meaning }}</div>
                      <input v-else v-model="row.meaning" class="cell-input">
                    </td>
                    <td class="ops">
                      <button class="op-btn" :title="row.editing ? t('cognitive.glossary.opsSave') : t('cognitive.glossary.opsEdit')" @click="row.editing = !row.editing">{{ row.editing ? '✓' : '✎' }}</button>
                      <button class="op-btn del" :title="t('cognitive.glossary.opsDelete')" @click="entryRows = entryRows.filter(r => r.id !== row.id)">✕</button>
                    </td>
                  </tr>
                  <tr v-if="!filteredEntryRows.length">
                    <td colspan="4" class="empty-row">{{ t('cognitive.glossary.empty') }}</td>
                  </tr>
                </tbody>
              </table>
              <ListPagination
                v-model:offset="entryOffset"
                v-model:limit="entryLimit"
                :total="filteredEntryRows.length"
                :count-suffix="t('cognitive.glossary.totalCountSuffix')"
                :page-size-label="t('cognitive.glossary.pageSize')" />
            </template>
          </div>
        </section>
      </div>
    </div>

    <!-- ── 领域 ── -->
    <div v-show="activeTab === GlossaryTabEnum.Domain" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.domainPaneTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.domainPaneSubtitle') }}</p>
        </div>
        <div class="head-actions">
          <button class="g-btn primary" type="button" @click="openDomainModal">{{ t('cognitive.glossary.createDomain') }}</button>
        </div>
      </div>
      <section class="panel">
        <div class="panel-head">{{ t('cognitive.glossary.domainListTitle') }}</div>
        <div class="panel-body">
          <BackendGapState
            v-if="domainsResult.state === BackendStateEnum.Error"
            :state="domainsResult.state"
            :message="domainsResult.message"
            @retry="loadDomains" />
          <BackendGapState
            v-else-if="domainsResult.state === BackendStateEnum.Gap"
            :state="domainsResult.state"
            :message="domainsResult.message" />
          <template v-else>
            <div
              :class="['cat-node', { active: selectedDomainKey === '' }]"
              @click="selectedDomainKey = ''">
              <span class="cat-node-label">{{ t('cognitive.glossary.domainAll') }}</span>
              <span class="cnt">{{ totalDomainCount }}</span>
            </div>
            <div
              v-for="d in domainList"
              :key="d.key"
              :class="['cat-node', { active: selectedDomainKey === d.key }]"
              @click="selectedDomainKey = d.key">
              <span class="cat-node-label">{{ d.label }}</span>
              <span class="cnt">{{ d.count }}</span>
            </div>
            <div v-if="!domainList.length" class="empty-hint">{{ t('cognitive.glossary.empty') }}</div>
          </template>
        </div>
      </section>
    </div>

    <!-- ── 分类 (只读 · 消费知识建模 CategoryDef) ── -->
    <div v-show="activeTab === GlossaryTabEnum.Category" class="pane">
      <div class="pane-head">
        <div>
          <h2 class="pane-title">{{ t('cognitive.glossary.categoryPaneTitle') }}</h2>
          <p class="pane-sub">{{ t('cognitive.glossary.categoryPaneSubtitle') }}</p>
        </div>
      </div>
      <div class="layout cat-layout">
        <aside class="panel cat-tree">
          <div class="panel-head-row">
            <span>{{ t('cognitive.glossary.catTreeTitle') }}</span>
            <span class="cat-readonly-tag">{{ t('cognitive.glossary.readonly') }}</span>
          </div>
          <div class="panel-body cat-body">
            <BackendGapState
              v-if="categoryResult.state === BackendStateEnum.Error"
              :state="categoryResult.state"
              :message="categoryResult.message"
              @retry="loadCategories" />
            <BackendGapState
              v-else-if="categoryResult.state === BackendStateEnum.Gap"
              :state="categoryResult.state"
              :message="categoryResult.message" />
            <template v-else-if="categoryResult.data?.nodes">
              <template v-for="node in categoryResult.data.nodes" :key="node.key">
                <div
                  :class="['cat-node', { active: selectedCatKey === node.key }]"
                  @click="selectedCatKey = node.key">
                  <span class="cat-node-label">{{ node.label }}</span>
                  <span class="cnt">{{ node.count }}</span>
                </div>
                <div
                  v-for="child in node.children"
                  :key="child.key"
                  :class="['cat-node', 'child', { active: selectedCatKey === child.key }]"
                  @click="selectedCatKey = child.key">
                  <span class="cat-node-label">{{ child.label }}</span>
                  <span class="cnt">{{ child.count }}</span>
                </div>
              </template>
            </template>
            <div v-else class="empty-hint">{{ t('cognitive.glossary.empty') }}</div>
          </div>
        </aside>
        <section class="panel cat-detail-panel">
          <div class="cat-detail-body">
            <BackendGapState
              v-if="!selectedCatKey"
              :state="BackendStateEnum.Empty"
              :message="t('cognitive.glossary.catSelectHint')" />
            <BackendGapState
              v-else
              :state="BackendStateEnum.Gap"
              :message="t('cognitive.glossary.categoryDetailGap')" />
          </div>
        </section>
      </div>
    </div>

    <!-- ── 新建领域弹窗 ── -->
    <n-modal v-model:show="domainModalVisible" preset="card" :title="t('cognitive.glossary.createDomain')" style="width: 420px">
      <div class="modal-form">
        <div class="mf-field">
          <label>{{ t('cognitive.glossary.domainName') }} <span class="mf-required">*</span></label>
          <n-input v-model:value="domainForm.name" :placeholder="t('cognitive.glossary.domainNamePlaceholder')" @update:value="domainNameError = false" />
          <div v-if="domainNameError" class="mf-error">{{ t('cognitive.glossary.domainNameRequired') }}</div>
        </div>
        <div class="mf-field">
          <label>{{ t('cognitive.glossary.domainOwner') }}</label>
          <n-input v-model:value="domainForm.owner" :placeholder="t('cognitive.glossary.domainOwnerPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="modal-footer">
          <n-button @click="domainModalVisible = false">{{ t('Cancel') }}</n-button>
          <n-button type="primary" :loading="creatingDomain" @click="submitDomain">{{ t('cognitive.glossary.domainCreate') }}</n-button>
        </div>
      </template>
    </n-modal>

    <!-- ── 导入字典弹窗 ── -->
    <n-modal v-model:show="importDictVisible" preset="card" :title="t('cognitive.glossary.importDictionary')" style="width: 480px">
      <div class="modal-form">
        <div class="mf-field">
          <label>{{ t('cognitive.glossary.importFile') }}</label>
          <n-upload
            :max="1"
            accept=".csv,.xlsx,.xls,.json,.txt"
            :default-upload="false"
            @change="handleImportFileChange">
            <n-button>{{ t('cognitive.glossary.selectFile') }}</n-button>
          </n-upload>
          <div v-if="importDictFile" class="mf-file-name">{{ importDictFile.name }}</div>
        </div>
        <div class="mf-field">
          <label>{{ t('cognitive.glossary.dictKey') }}</label>
          <n-input v-model:value="importDictKey" :placeholder="t('cognitive.glossary.dictKeyPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="modal-footer">
          <n-button @click="importDictVisible = false">{{ t('Cancel') }}</n-button>
          <n-button type="primary" :loading="importingDict" :disabled="!importDictFile" @click="handleImportDictionary">{{ t('cognitive.glossary.importConfirm') }}</n-button>
        </div>
      </template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NInput, NModal, NUpload, useDialog, useMessage } from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  createGlossaryDictEntry,
  createGlossaryDomain,
  createGlossaryTerm,
  getGlossaryCategories,
  getGlossaryDictionaries,
  getGlossaryDictionaryEntries,
  getGlossaryDomains,
  getGlossaryStats,
  getGlossarySynonyms,
  getGlossaryTerms,
  importGlossaryDictionary
} from '../api/glossary.api'
import type { CreateDomainPayload, CreateTermPayload } from '../api/glossary.api'
import BackendGapState from '../components/BackendGapState.vue'
import ListPagination from '../components/ListPagination.vue'
import { BackendStateEnum, GlossaryTabEnum, type BackendResult, type GlossaryTab } from '../types'

// ── Local types ──────────────────────────────────────────────────────────────

interface GlossaryStats {
  terms: number
  defined: number
  dictionaries: number
  categories: number
  pending_define: number
  pending_merge: number
}

interface SourceTerm {
  id?: string
  term: string
  definition?: string
  usage?: string
  note?: string
  aliases?: string[]
  category?: string
  status?: string
  updated_at?: string
}

interface SynonymItem {
  id: string
  term: string
  aliases: string[]
  status?: string
  category?: string
}

interface DictionaryItem {
  key: string
  alias?: string
  entry_count: number
}

interface DictEntryItem {
  code: string
  label: string
  meaning?: string
  state?: string
}

interface DictEntriesData {
  key: string
  alias?: string
  entries: DictEntryItem[]
}

interface DomainItem {
  key: string
  label: string
  count: number
  owner?: string
}

interface DomainsData {
  items: DomainItem[]
  total: number
}

interface CategoryNode {
  key: string
  label: string
  count: number
  children?: CategoryNode[]
}

interface CategoriesData {
  total: number
  nodes: CategoryNode[] | null
}

// ── 编辑行类型 ───────────────────────────────────────────────────────────────

interface TermRow {
  id: string
  term: string
  definition: string
  note: string
  editing: boolean
}

interface SynRow {
  id: string
  term: string
  aliases: string
  editing: boolean
}

interface EntryRow {
  id: string
  code: string
  label: string
  meaning: string
  editing: boolean
}

// ── Reactive state ───────────────────────────────────────────────────────────

const message = useMessage()
const dialog = useDialog()

const statsResult = ref<BackendResult<GlossaryStats>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const termsResult = ref<BackendResult<{ items: SourceTerm[] }>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const synonymsResult = ref<BackendResult<{ items: SynonymItem[] }>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const dictionariesResult = ref<BackendResult<{ items: DictionaryItem[] }>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const dictEntriesResult = ref<BackendResult<DictEntriesData>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const domainsResult = ref<BackendResult<DomainsData>>({ state: BackendStateEnum.Gap, data: null, message: '' })
const categoryResult = ref<BackendResult<CategoriesData>>({ state: BackendStateEnum.Gap, data: null, message: '' })

const activeTab = ref<GlossaryTab>(GlossaryTabEnum.Overview)
const selectedDictKey = ref('')
const selectedDomainKey = ref('')
const selectedCatKey = ref('')
const termSearch = ref('')
const synSearch = ref('')

// ── 编辑行数据（前端态，源自后端，可本地增删改）──────────────────────────────

const termRows = ref<TermRow[]>([])
const synRows = ref<SynRow[]>([])
const entryRows = ref<EntryRow[]>([])

const newTerm = reactive({ term: '', definition: '', note: '' })
const newSyn = reactive({ term: '', aliases: '' })
const newEntry = reactive({ code: '', label: '', meaning: '' })

// ── 分页 state（客户端分页，后端暂无分页参数）─────────────────────────────────
const termOffset = ref(0)
const termLimit = ref(10)
const synOffset = ref(0)
const synLimit = ref(10)
const entryOffset = ref(0)
const entryLimit = ref(10)
const entrySearch = ref('')

// ── Computed ─────────────────────────────────────────────────────────────────

const dictList = computed<DictionaryItem[]>(() => dictionariesResult.value.data?.items ?? [])
const selectedDictLabel = computed(() => {
  if (!selectedDictKey.value) return ''
  const d = dictList.value.find(item => item.key === selectedDictKey.value)
  return d?.alias || d?.key || ''
})

const filteredTermRows = computed(() => {
  const q = termSearch.value.trim().toLowerCase()
  if (!q) return termRows.value
  return termRows.value.filter(r => r.term.toLowerCase().includes(q) || r.definition.toLowerCase().includes(q) || r.note.toLowerCase().includes(q))
})

const filteredSynRows = computed(() => {
  const q = synSearch.value.trim().toLowerCase()
  if (!q) return synRows.value
  return synRows.value.filter(r => r.term.toLowerCase().includes(q) || r.aliases.toLowerCase().includes(q))
})

const pagedTermRows = computed(() => {
  return filteredTermRows.value.slice(termOffset.value, termOffset.value + termLimit.value)
})

const pagedSynRows = computed(() => {
  return filteredSynRows.value.slice(synOffset.value, synOffset.value + synLimit.value)
})

const filteredEntryRows = computed(() => {
  const q = entrySearch.value.trim().toLowerCase()
  if (!q) return entryRows.value
  return entryRows.value.filter(r => r.code.toLowerCase().includes(q) || r.label.toLowerCase().includes(q) || r.meaning.toLowerCase().includes(q))
})

const pagedEntryRows = computed(() => {
  return filteredEntryRows.value.slice(entryOffset.value, entryOffset.value + entryLimit.value)
})

// ── 领域 ─────────────────────────────────────────────────────────────────────

const domainList = computed<DomainItem[]>(() => domainsResult.value.data?.items ?? [])
const totalDomainCount = computed(() => domainsResult.value.data?.total ?? domainList.value.reduce((sum, d) => sum + d.count, 0))

const domainModalVisible = ref(false)
const creatingDomain = ref(false)
const domainNameError = ref(false)
const domainForm = reactive<{ name: string; owner: string }>({ name: '', owner: '' })

function openDomainModal(): void {
  domainForm.name = ''
  domainForm.owner = ''
  domainNameError.value = false
  domainModalVisible.value = true
}

async function submitDomain(): Promise<void> {
  const name = domainForm.name.trim()
  if (!name) { domainNameError.value = true; return }
  creatingDomain.value = true
  const payload: CreateDomainPayload = { name, owner: domainForm.owner.trim() || undefined }
  const res = await createGlossaryDomain(payload)
  creatingDomain.value = false
  if (res.state === BackendStateEnum.Ready) {
    message.success('领域已创建')
    domainModalVisible.value = false
    void loadDomains()
    void loadStats()
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '创建失败')
  }
}

// ── Tab config ───────────────────────────────────────────────────────────────

const tabs: { key: GlossaryTab; label: string }[] = [
  { key: GlossaryTabEnum.Overview, label: 'cognitive.glossary.tabOverview' },
  { key: GlossaryTabEnum.Term, label: 'cognitive.glossary.tabTerm' },
  { key: GlossaryTabEnum.Synonym, label: 'cognitive.glossary.tabSynonym' },
  { key: GlossaryTabEnum.Dictionary, label: 'cognitive.glossary.tabDictionary' },
  { key: GlossaryTabEnum.Domain, label: 'cognitive.glossary.tabDomain' },
  { key: GlossaryTabEnum.Category, label: 'cognitive.glossary.tabCategory' }
]

// ── Helpers ──────────────────────────────────────────────────────────────────

let rowSeq = 0
function nextId(prefix: string): string {
  rowSeq += 1
  return `${prefix}-${rowSeq}`
}

function parseAliases(text: string): string[] {
  return text.split(/[，,]/).map(s => s.trim()).filter(Boolean)
}

// ── 词条：新建/编辑/删除 ─────────────────────────────────────────────────────

const creatingTerm = ref(false)

async function commitNewTerm(): Promise<void> {
  const term = newTerm.term.trim()
  if (!term) return
  creatingTerm.value = true
  const payload: CreateTermPayload = {
    term,
    definition: newTerm.definition.trim() || undefined,
    usage: newTerm.note.trim() || undefined
  }
  const res = await createGlossaryTerm(payload)
  creatingTerm.value = false
  if (res.state === BackendStateEnum.Ready) {
    message.success('词条已创建')
    newTerm.term = ''
    newTerm.definition = ''
    newTerm.note = ''
    termOffset.value = 0
    await loadTerms()
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '创建失败')
  }
}

function toggleEditTerm(row: TermRow): void {
  row.editing = !row.editing
}

function deleteTerm(row: TermRow): void {
  dialog.warning({
    title: t('cognitive.glossary.opsDelete'),
    content: t('cognitive.glossary.confirmDeleteTerm'),
    positiveText: t('cognitive.glossary.opsDelete'),
    negativeText: t('Cancel'),
    onPositiveClick: () => { termRows.value = termRows.value.filter(r => r.id !== row.id) }
  })
}

// ── 同义词：新建/编辑/删除 ───────────────────────────────────────────────────

function commitNewSyn(): void {
  const term = newSyn.term.trim()
  if (!term) return
  synRows.value.unshift({
    id: nextId('s'),
    term,
    aliases: newSyn.aliases.trim(),
    editing: false
  })
  newSyn.term = ''
  newSyn.aliases = ''
}

function toggleEditSyn(row: SynRow): void {
  row.editing = !row.editing
}

function deleteSyn(row: SynRow): void {
  dialog.warning({
    title: t('cognitive.glossary.opsDelete'),
    content: t('cognitive.glossary.confirmDeleteSyn'),
    positiveText: t('cognitive.glossary.opsDelete'),
    negativeText: t('Cancel'),
    onPositiveClick: () => { synRows.value = synRows.value.filter(r => r.id !== row.id) }
  })
}

// ── 字典值：新建 ─────────────────────────────────────────────────────────────

const creatingEntry = ref(false)

async function commitNewEntry(): Promise<void> {
  const code = newEntry.code.trim()
  if (!code) return
  if (!selectedDictKey.value) { message.warning('请先选择字典'); return }
  creatingEntry.value = true
  const res = await createGlossaryDictEntry(selectedDictKey.value, {
    code,
    label: newEntry.label.trim(),
    meaning: newEntry.meaning.trim() || undefined
  })
  creatingEntry.value = false
  if (res.state === BackendStateEnum.Ready) {
    message.success('字典值已创建')
    newEntry.code = ''
    newEntry.label = ''
    newEntry.meaning = ''
    entryOffset.value = 0
    await onSelectDict(selectedDictKey.value)
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '创建失败')
  }
}

// ── 导入字典弹窗 ─────────────────────────────────────────────────────────────

const importDictVisible = ref(false)
const importingDict = ref(false)
const importDictFile = ref<File | null>(null)
const importDictKey = ref('')

function onImportDictionary(): void {
  importDictVisible.value = true
  importDictFile.value = null
  importDictKey.value = ''
}

function handleImportFileChange(data: { fileList: UploadFileInfo[] }): void {
  const file = data.fileList[0]?.file
  importDictFile.value = file ?? null
}

async function handleImportDictionary(): Promise<void> {
  if (!importDictFile.value) { message.warning(t('cognitive.glossary.importFile')); return }
  importingDict.value = true
  const res = await importGlossaryDictionary(importDictFile.value, importDictKey.value.trim() || undefined)
  importingDict.value = false
  if (res.state === BackendStateEnum.Ready) {
    message.success('字典导入成功')
    importDictVisible.value = false
    void loadDictionaries()
    void loadStats()
  } else if (res.state === BackendStateEnum.Gap) {
    message.warning('当前功能暂不可用')
  } else {
    message.error(res.message || '导入失败')
  }
}

// ── Data loaders ─────────────────────────────────────────────────────────────

async function loadStats(): Promise<void> {
  statsResult.value = (await getGlossaryStats()) as BackendResult<GlossaryStats>
}

async function loadTerms(): Promise<void> {
  const res = (await getGlossaryTerms()) as BackendResult<{ items: SourceTerm[] }>
  termsResult.value = res
  if (res.state === BackendStateEnum.Ready && res.data) {
    termRows.value = res.data.items.map(item => ({
      id: item.id ?? item.term,
      term: item.term,
      definition: item.definition ?? '',
      note: item.usage ?? item.note ?? '',
      editing: false
    }))
  }
}

async function loadSynonyms(): Promise<void> {
  const res = (await getGlossarySynonyms()) as BackendResult<{ items: SynonymItem[] }>
  synonymsResult.value = res
  if (res.state === BackendStateEnum.Ready && res.data) {
    synRows.value = res.data.items.map(item => ({
      id: item.id,
      term: item.term,
      aliases: item.aliases.join('，'),
      editing: false
    }))
  }
}

async function loadDictionaries(): Promise<void> {
  dictionariesResult.value = (await getGlossaryDictionaries()) as BackendResult<{ items: DictionaryItem[] }>
}

async function loadDomains(): Promise<void> {
  domainsResult.value = (await getGlossaryDomains()) as BackendResult<DomainsData>
}

async function loadCategories(): Promise<void> {
  categoryResult.value = (await getGlossaryCategories()) as BackendResult<CategoriesData>
}

async function onSelectDict(key: string): Promise<void> {
  selectedDictKey.value = key
  const res = (await getGlossaryDictionaryEntries(key)) as BackendResult<DictEntriesData>
  dictEntriesResult.value = res
  if (res.state === BackendStateEnum.Ready && res.data) {
    entryRows.value = res.data.entries.map((item, idx) => ({
      id: `${key}-${idx}-${item.code}`,
      code: item.code,
      label: item.label,
      meaning: item.meaning ?? '',
      editing: false
    }))
  } else {
    entryRows.value = []
  }
}

watch(termSearch, () => { termOffset.value = 0 })
watch(synSearch, () => { synOffset.value = 0 })
watch(entrySearch, () => { entryOffset.value = 0 })

onMounted(() => {
  void loadStats()
  void loadTerms()
  void loadSynonyms()
  void loadDictionaries()
  void loadDomains()
  void loadCategories()
})
</script>

<style lang="scss" scoped>
.glossary-page {
  padding: 24px 30px 56px;
  color: var(--ink);
}

/* ── 页头 ── */
.page-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 18px;
  margin-bottom: 14px;
}

.page-title {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 28px;
  line-height: 1.1;
  color: var(--ink);
  margin: 0;
}

.page-sub {
  margin-top: 7px;
  max-width: 760px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.7;
}

/* ── Pane head ── */
.pane-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 18px;
  margin-bottom: 18px;
}

.pane-title {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 19px;
  line-height: 1.2;
  color: var(--ink);
  margin: 0;
}

.pane-sub {
  margin-top: 6px;
  max-width: 640px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.7;
}

/* ── Buttons ── */
.head-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  flex-shrink: 0;
}

.g-btn {
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  color: var(--muted);
  font-size: 12px;
  font-weight: 800;
  padding: 8px 13px;
  cursor: pointer;
  font-family: inherit;
  transition: border-color 0.12s, color 0.12s;

  &:hover {
    border-color: var(--graph);
    color: var(--graph);
  }

  &.primary {
    background: linear-gradient(135deg, #B57A4E, #8A5A3A);
    border-color: #8A5A3A;
    color: #f1f5f9;

    &:hover {
      opacity: 0.9;
    }
  }
}

/* ── Tabs ── */
.tabs {
  display: flex;
  border-bottom: 2px solid var(--line);
  margin-bottom: 16px;
}

.tab {
  padding: 9px 18px;
  border: 0;
  border-bottom: 2px solid transparent;
  margin-bottom: -2px;
  background: none;
  color: var(--muted);
  font-size: 13px;
  font-weight: 700;
  font-family: inherit;
  cursor: pointer;
  transition: color 0.12s;

  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

/* ── Overview ── */
.ov-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 16px;
}

.ov-card {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  padding: 18px 16px;
  cursor: pointer;
  transition: border-color 0.12s, background 0.12s;

  &:hover {
    border-color: rgba(181, 122, 78, 0.45);
    background: rgba(181, 122, 78, 0.05);
  }
}

.ov-num {
  font-family: Georgia, serif;
  font-size: 30px;
  color: var(--graph);
  line-height: 1;
  margin-bottom: 6px;
}

.ov-label {
  font-size: 13px;
  font-weight: 800;
  color: var(--ink);
  margin-bottom: 4px;
}

.ov-sub {
  font-size: 11px;
  color: var(--muted);
  line-height: 1.55;
}

.ov-todo {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 16px;
}

.ov-todo-card {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  padding: 14px 16px;
  cursor: pointer;
  transition: border-color 0.12s, background 0.12s;

  &:hover {
    border-color: rgba(166, 106, 46, 0.45);
    background: rgba(166, 106, 46, 0.04);
  }
}

.ot-head {
  font-size: 13px;
  font-weight: 800;
  color: var(--gap);
  margin-bottom: 8px;
}

.ot-body { font-size: 11px; color: var(--muted); line-height: 1.75; }
.ot-link { color: var(--graph); }

/* ── Layout ── */
.layout {
  display: grid;
  gap: 14px;
  align-items: start;
}

.dict-layout { grid-template-columns: 200px minmax(0, 1fr); }
.cat-layout { grid-template-columns: 300px minmax(0, 1fr); }
.cat-detail-panel { padding: 0; }
.cat-detail-body { padding: 18px 20px; min-height: 300px; }
.cat-readonly-tag { font-size: 10px; color: var(--faint); font-weight: 600; }

/* ── Panel ── */
.panel {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  overflow: hidden;
}

.panel-head {
  padding: 11px 13px;
  border-bottom: 1px solid var(--line);
  background: var(--paper);
  font-size: 12px;
  font-weight: 900;
  color: var(--ink);
}

.panel-head-row {
  padding: 11px 13px;
  border-bottom: 1px solid var(--line);
  background: var(--paper);
  font-size: 12px;
  font-weight: 900;
  color: var(--ink);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.panel-count {
  font-size: 10px;
  color: var(--muted);
  font-weight: 600;
}

.panel-body { padding: 8px; }

/* ── Search ── */
.g-search {
  width: 100%;
  box-sizing: border-box;
  padding: 9px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  color: var(--ink);
  font-size: 12px;
  font-family: inherit;
  margin-bottom: 10px;
  outline: none;

  &::placeholder { color: var(--faint); }
  &:focus { border-color: rgba(181, 122, 78, 0.5); }
}

/* ── Edit table ── */
.edit-table {
  width: 100%;
  font-size: 12px;
  border-collapse: collapse;

  th {
    text-align: left;
    padding: 8px 10px;
    font-size: 10px;
    font-weight: 900;
    color: var(--faint);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    border-bottom: 1px solid var(--line);
  }

  td {
    padding: 8px 10px;
    border-bottom: 1px solid rgba(216, 225, 220, 0.5);
    vertical-align: middle;
  }

  tr.new-row {
    background: rgba(181, 122, 78, 0.06);

    td { border-bottom: 2px solid rgba(181, 122, 78, 0.3); }
  }

  tr.data-row:hover td { background: rgba(181, 122, 78, 0.04); }

  tr.editing td:not(.ops) { background: rgba(181, 122, 78, 0.06); }
}

.cell-text {
  color: var(--ink);
  font-size: 12px;
  line-height: 1.5;
  min-height: 18px;
}

.cell-note {
  color: var(--muted);
  font-size: 11px;
}

.cell-code {
  font-family: 'SF Mono', Menlo, monospace;
  color: var(--graph);
}

.chip-cell {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
}

.syn-std {
  font-weight: 800;
  font-size: 13px;
  color: var(--graph);
}

.syn-arrow {
  color: var(--faint);
  font-size: 11px;
  font-weight: 700;
  margin-right: 2px;
}

.syn-empty {
  color: var(--faint);
  font-size: 11px;
  font-style: italic;
}

.cell-input {
  width: 100%;
  box-sizing: border-box;
  background: transparent;
  border: 0;
  outline: 0;
  color: var(--ink);
  font-size: 12px;
  font-family: inherit;
  padding: 2px 0;

  &::placeholder { color: var(--faint); font-style: italic; }
  &:focus { background: rgba(181, 122, 78, 0.1); border-radius: 4px; padding: 2px 6px; margin: 0 -6px; }

  &.code-input { font-family: 'SF Mono', Menlo, monospace; color: var(--graph); }
}

/* ── Chips ── */
.chip {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 3px 9px;
  font-size: 10px;
  font-weight: 700;
  background: rgba(181, 122, 78, 0.12);
  color: var(--graph);

  &.alias {
    background: rgba(127, 140, 141, 0.14);
    color: var(--muted);
  }
}

/* ── Ops ── */
.ops {
  text-align: right;
  white-space: nowrap;
}

.op-btn {
  min-width: 24px;
  height: 24px;
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--muted);
  font-size: 12px;
  cursor: pointer;
  font-family: inherit;

  &:hover {
    border-color: var(--graph);
    color: var(--graph);
    background: rgba(181, 122, 78, 0.08);
  }

  &.del:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: rgba(199, 107, 91, 0.08);
  }
}

.empty-row {
  text-align: center;
  color: var(--faint);
  font-size: 12px;
  padding: 24px 10px;
}

/* ── Category sidebar ── */
.cat-body { padding: 4px 0; }
.cat-list { display: flex; flex-direction: column; gap: 2px; }

.cat-node {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  font-size: 12px;
  color: var(--muted);
  cursor: pointer;
  transition: background 0.1s, color 0.1s;

  &:hover, &.active {
    background: rgba(181, 122, 78, 0.08);
    color: var(--ink);
  }

  &.child { font-size: 11px; }

  &.linkable {
    .cat-node-label { text-decoration: underline; text-underline-offset: 2px; }
  }
}

.cat-node-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cnt {
  margin-left: auto;
  font-size: 10px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
  flex-shrink: 0;
}

/* ── Detail blocks (shared) ── */
.d-block {
  border: 1px solid var(--line);
  border-radius: 11px;
  background: var(--paper);
  padding: 11px 12px;
}

.d-primary {
  border-color: rgba(181, 122, 78, 0.4);
  background: rgba(181, 122, 78, 0.05);
}

.d-label {
  font-size: 10px;
  font-weight: 900;
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin-bottom: 7px;
}

.d-ref {
  font-size: 11px;
  color: var(--muted);
  line-height: 1.7;
}

.term-aliases {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}

/* ── Detail panel ── */
.detail-panel { min-height: 400px; }
.detail-body { padding: 14px; }

/* ── Footer ── */
.footer-note {
  margin-top: 14px;
  border: 1px solid rgba(181, 122, 78, 0.25);
  border-radius: 12px;
  padding: 11px 13px;
  background: rgba(181, 122, 78, 0.07);
  color: var(--muted);
  font-size: 12px;
  line-height: 1.7;

  b { margin-right: 6px; color: var(--graph); }
}

.empty-hint {
  padding: 16px;
  color: var(--faint);
  font-size: 12px;
  text-align: center;
}

/* ── Modal form ── */
.modal-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.mf-field {
  display: flex;
  flex-direction: column;
  gap: 4px;

  label {
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
  }
}

.mf-required {
  color: var(--danger);
  margin-left: 2px;
}

.mf-error {
  color: var(--danger);
  font-size: 12px;
  margin-top: 5px;
}

.mf-file-name {
  margin-top: 4px;
  font-size: 11px;
  color: var(--graph);
  font-weight: 700;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media (max-width: 1100px) {
  .layout, .dict-layout, .cat-layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .ov-grid { grid-template-columns: minmax(0, 1fr); }
  .ov-todo { grid-template-columns: 1fr; }
}
</style>
