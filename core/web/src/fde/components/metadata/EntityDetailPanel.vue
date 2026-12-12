<template>
  <template v-if="object && detailResult.state === ServiceStateEnum.Ready && detailResult.data">
    <div class="entity-detail-header">
      <div style="flex:1;min-width:0">
        <div class="entity-detail-raw">{{ object.raw || object.id }} · {{ object.src || '—' }} · {{ srcIcon(object.src_type) }} {{ object.src_type || '—' }}</div>
        <div class="entity-detail-biz-wrap">
          <input class="entity-detail-biz-input" :value="object.biz" :placeholder="t('cognitive.metadataGovernance.bizPlaceholder')" @change="onEntityBizChange($event)">
          <div class="alias-inline">
            <span class="al-lbl">{{ t('cognitive.metadataGovernance.aliases') }}</span>
            <input class="alias-input" :value="object.aliases.join('、')" :placeholder="t('cognitive.metadataGovernance.aliasPlaceholder')" @change="onAliasChange($event)">
          </div>
        </div>
      </div>
    </div>

    <div class="detail-tabs">
      <span :class="['dtab', { active: activeTab === 'fields' }]" @click="activeTab = 'fields'">{{ t('cognitive.metadataGovernance.tabFieldDetail') }}<span class="dtab-cnt">{{ detailResult.data?.fields.length ?? 0 }}</span></span>
      <span :class="['dtab', { active: activeTab === 'preview' }]" @click="activeTab = 'preview'">{{ t('cognitive.metadataGovernance.tabDataPreview') }}</span>
      <span :class="['dtab', { active: activeTab === 'metrics' }]" @click="activeTab = 'metrics'">{{ t('cognitive.metadataGovernance.tabMetricDetail') }}<span class="dtab-cnt">{{ metricCandidates.length }}</span></span>
    </div>

    <div v-if="activeTab === 'fields'">
      <!-- 指标待确认提示条（点击跳指标详情 tab） -->
      <button
        v-if="metricCandidates.length"
        class="metric-pending-bar"
        @click="activeTab = 'metrics'">
        <span class="mpb-ico">◈</span>
        <span class="mpb-text">{{ t('cognitive.metadataGovernance.metricPendingHint', { n: metricCandidates.length }) }}</span>
        <span class="mpb-arrow">→</span>
      </button>

      <!-- AI 推荐中文名区 -->
      <div class="recommend-block">
        <div class="recommend-head">
          <div class="recommend-title">
            <span class="recommend-ico">✦</span>
            <span>{{ t('cognitive.metadataGovernance.recommendBiz') }}</span>
            <span class="recommend-sub">{{ t('cognitive.metadataGovernance.recommendBizSub') }}</span>
          </div>
          <button
            class="recommend-trigger"
            :disabled="recommending || patching"
            @click="emit('triggerBizRecommend')">
            <span v-if="bizRecommend.state === ServiceStateEnum.Loading">{{ t('cognitive.metadataGovernance.recommendLoading') }}</span>
            <span v-else>{{ t('cognitive.metadataGovernance.recommendBiz') }}</span>
          </button>
        </div>
        <div class="recommend-body">
          <ServiceGapState
            v-if="bizRecommend.state === ServiceStateEnum.Gap || bizRecommend.state === ServiceStateEnum.Error"
            :state="bizRecommend.state"
            :message="t('cognitive.metadataGovernance.recommendBizGap')" />
          <div v-else-if="bizRecommend.state === ServiceStateEnum.Ready && !suggestionsByField.length" class="recommend-empty">
            {{ t('cognitive.metadataGovernance.recommendEmpty') }}
          </div>
          <div v-else class="recommend-list">
            <div v-for="g in suggestionsByField" :key="g.field.name" class="recommend-field">
              <span class="recommend-field-name">{{ g.field.name }}</span>
              <span
                v-for="s in g.items"
                :key="s.biz"
                class="recommend-chip"
                @click="emit('adoptBiz', g.field, s)">
                <span class="recommend-chip-biz">{{ s.biz }}</span>
                <span class="recommend-chip-conf">{{ Math.round(s.confidence * 100) }}%</span>
                <span class="recommend-chip-adopt">{{ t('cognitive.metadataGovernance.recommendAdopt') }}</span>
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- AI 推荐指标区 → 移到"指标详情"tab -->

      <table v-if="detailResult.data.fields.length" class="field-sub-table">
        <thead>
          <tr>
            <th>{{ t('cognitive.metadataGovernance.fieldName') }}</th>
            <th>{{ t('cognitive.metadataGovernance.fieldBiz') }}</th>
            <th>{{ t('cognitive.metadataGovernance.fieldType') }}</th>
            <th>{{ t('cognitive.metadataGovernance.fieldSynonyms') }}</th>
            <th>{{ t('cognitive.metadataGovernance.fieldSample') }}</th>
            <th>{{ t('cognitive.metadataGovernance.fieldStatus') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="f in fieldPage.items" :key="f.name">
            <td class="f-name">{{ f.name }}</td>
            <td><input class="field-biz-input" :value="f.biz" :placeholder="t('cognitive.metadataGovernance.fieldBizPlaceholder')" @change="onFieldBizChange(f, $event)"></td>
            <td class="f-type">{{ f.type }}</td>
            <td>
              <div v-if="f.synonyms.length" class="field-syn-chips">
                <span v-for="(s, si) in f.synonyms" :key="si" :class="['field-syn-chip', { locked: s.locked }]">{{ s.value }}</span>
              </div>
              <span v-else class="f-dash">—</span>
            </td>
            <td class="sample-cell">{{ f.top_vals[0]?.v || '—' }}</td>
            <td><span :class="['fbadge', fieldStatusClass(f.status)]">{{ fieldStatusLabel(f.status) }}</span></td>
          </tr>
        </tbody>
      </table>
      <div v-else class="no-field">{{ t('cognitive.metadataGovernance.noFields') }}</div>
      <ListPagination v-bind="fieldPage.controls" label="元数据字段分页" />
    </div>

    <div v-else-if="activeTab === 'preview'">
      <ServiceGapState
        v-if="!hasPreviewRows"
        :state="ServiceStateEnum.Gap"
        :message="t('cognitive.metadataGovernance.profilingNotConnectedDesc')" />
      <div v-else class="preview-wrap">
        <table class="preview-table">
          <thead>
            <tr>
              <th class="preview-row-num">#</th>
              <th v-for="key in previewKeys" :key="key">{{ key }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(row, ri) in previewPage.items" :key="previewPage.offset + ri">
              <td class="preview-row-num">{{ previewPage.offset + ri + 1 }}</td>
              <td v-for="key in previewKeys" :key="key">
                <span v-if="row[key] === null || row[key] === '' || row[key] === undefined" class="preview-null">null</span>
                <template v-else>{{ row[key] }}</template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <ListPagination v-bind="previewPage.controls" label="元数据预览行分页" />
    </div>

    <!-- 指标详情 tab -->
    <div v-else-if="activeTab === 'metrics'">
      <div class="recommend-block">
        <div class="recommend-head">
          <div class="recommend-title">
            <span class="recommend-ico">◈</span>
            <span>{{ t('cognitive.metadataGovernance.recommendMetrics') }}</span>
            <span class="recommend-sub">{{ t('cognitive.metadataGovernance.recommendMetricsSub') }}</span>
          </div>
          <button
            class="recommend-trigger"
            :disabled="recommending || patching"
            @click="emit('triggerMetricRecommend')">
            <span v-if="metricRecommend.state === ServiceStateEnum.Loading">{{ t('cognitive.metadataGovernance.recommendMetricLoading') }}</span>
            <span v-else>{{ t('cognitive.metadataGovernance.recommendMetrics') }}</span>
          </button>
        </div>
        <div class="recommend-body">
          <ServiceGapState
            v-if="metricRecommend.state === ServiceStateEnum.Gap || metricRecommend.state === ServiceStateEnum.Error"
            :state="metricRecommend.state"
            :message="t('cognitive.metadataGovernance.recommendMetricGap')" />
          <div v-else-if="metricRecommend.state === ServiceStateEnum.Ready && !metricCandidates.length" class="recommend-empty">
            {{ t('cognitive.metadataGovernance.recommendMetricEmpty') }}
          </div>
          <div v-else class="metric-cards">
            <div v-for="(m, mi) in metricCandidates" :key="mi" class="metric-card">
              <div class="metric-card-head">
                <span class="metric-name">{{ m.name }}</span>
                <span class="metric-conf">{{ Math.round(m.confidence * 100) }}%</span>
              </div>
              <div class="metric-card-meta">
                <span class="metric-tag">{{ t('cognitive.metadataGovernance.metricType') }}: {{ m.term_type }}</span>
                <span class="metric-tag">{{ t('cognitive.metadataGovernance.metricLayer') }}: {{ m.layer }}</span>
                <span v-if="m.bound_entity" class="metric-tag">{{ t('cognitive.metadataGovernance.metricBound') }}: {{ m.bound_entity }}</span>
              </div>
              <div v-if="m.calc" class="metric-card-calc">{{ t('cognitive.metadataGovernance.metricCalc') }}: <code>{{ m.calc }}</code></div>
              <div class="metric-card-actions">
                <button class="metric-act confirm" @click="emit('metricAction', 'confirm', m)">{{ t('cognitive.metadataGovernance.metricConfirm') }}</button>
                <button class="metric-act reject" @click="emit('metricAction', 'reject', m)">{{ t('cognitive.metadataGovernance.metricReject') }}</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </template>
  <ServiceGapState
    v-else-if="detailResult.state === ServiceStateEnum.Error"
    :state="detailResult.state"
    :message="detailResult.message"
    @retry="$emit('retry')" />
  <div v-else-if="object" class="entity-detail-empty">{{ t('cognitive.metadataGovernance.loading') }}</div>
  <div v-else class="entity-detail-empty">{{ t('cognitive.metadataGovernance.selectObjectHint') }}</div>
</template>

<script setup lang="ts">
import ListPagination from '../ListPagination.vue'
import { useLocalList } from '../../composables/useLocalList'
import { t } from '@dintal/i18n'
import { computed, ref } from 'vue'
import ServiceGapState from '../ServiceGapState.vue'
import {
  ServiceStateEnum,
  MetadataSourceTypeEnum,
  type ServiceResult,
  type MetadataGovernanceField,
  type MetadataGovernanceObject,
  type MetadataGovernanceEntityDetail,
  type PatchCognitionRequest,
  type RecommendBizResponse,
  type RecommendSuggestion,
  type AiForgeDiscoverMetricsResponse,
  type AiForgeMetricCandidate
} from '../../types'

const props = defineProps<{
  object: MetadataGovernanceObject | null
  detailResult: ServiceResult<MetadataGovernanceEntityDetail>
  patching: boolean
  bizRecommend: ServiceResult<RecommendBizResponse>
  metricRecommend: ServiceResult<AiForgeDiscoverMetricsResponse>
  recommending: boolean
}>()

const emit = defineEmits<{
  retry: []
  patchField: [field: MetadataGovernanceField, body: PatchCognitionRequest, msg: string]
  patchEntity: [body: PatchCognitionRequest, msg: string]
  triggerBizRecommend: []
  triggerMetricRecommend: []
  adoptBiz: [field: MetadataGovernanceField, suggestion: RecommendSuggestion]
  metricAction: [action: 'confirm' | 'reject', metric: AiForgeMetricCandidate]
}>()

const activeTab = ref<'fields' | 'preview' | 'metrics'>('fields')
const fieldPage = useLocalList(() => props.detailResult.data?.fields ?? [], () => props.object?.id)
const previewPage = useLocalList(() => props.detailResult.data?.preview_rows ?? [], () => props.object?.id)

const hasPreviewRows = computed(() => props.detailResult.state === ServiceStateEnum.Ready && !!props.detailResult.data && props.detailResult.data.preview_rows.length > 0)
const previewKeys = computed<string[]>(() => {
  if (!hasPreviewRows.value || !props.detailResult.data) return []
  return Object.keys(props.detailResult.data.preview_rows[0] ?? {})
})

function srcIcon(type: string): string {
  switch (type) {
    case MetadataSourceTypeEnum.Db: return '🗄'
    case MetadataSourceTypeEnum.Api: return '🔌'
    case MetadataSourceTypeEnum.File: return '📁'
    case MetadataSourceTypeEnum.Mq: return '📨'
    case MetadataSourceTypeEnum.Upload: return '📤'
    default: return '◈'
  }
}

function fieldStatusClass(status: string): string {
  if (status === 'ok') return 'ok'
  if (status === 'ai') return 'ai'
  return 'none'
}
function fieldStatusLabel(status: string): string {
  if (status === 'ok') return t('cognitive.metadataGovernance.statusOk')
  if (status === 'ai') return t('cognitive.metadataGovernance.statusAi')
  return t('cognitive.metadataGovernance.statusNone')
}

function onEntityBizChange(ev: Event) {
  const next = (ev.target as HTMLInputElement).value.trim()
  if (!props.object || next === props.object.biz) return
  emit('patchEntity', { alias: next }, t('cognitive.metadataGovernance.saveBizSuccess'))
}

function onAliasChange(ev: Event) {
  const next = (ev.target as HTMLInputElement).value.split(/[、,，]+/).map(s => s.trim()).filter(Boolean)
  if (!props.object || next.join(',') === props.object.aliases.join(',')) return
  emit('patchEntity', { synonyms: next }, t('cognitive.metadataGovernance.saveSynonymsSuccess'))
}

function onFieldBizChange(field: MetadataGovernanceField, ev: Event) {
  const next = (ev.target as HTMLInputElement).value.trim()
  if (next === field.biz) return
  emit('patchField', field, { alias: next }, t('cognitive.metadataGovernance.saveBizSuccess'))
}

// ── AI 推荐中文名：按字段分组（每字段最多 3 个建议）────────────────────
const suggestionsByField = computed<{ field: MetadataGovernanceField; items: RecommendSuggestion[] }[]>(() => {
  const data = props.bizRecommend.data
  if (!data || !props.detailResult.data) return []
  const byName = new Map<string, RecommendSuggestion[]>()
  for (const s of data.suggestions) {
    if (!byName.has(s.name)) byName.set(s.name, [])
    byName.get(s.name)!.push(s)
  }
  const result: { field: MetadataGovernanceField; items: RecommendSuggestion[] }[] = []
  for (const f of props.detailResult.data.fields) {
    const items = (byName.get(f.name) ?? []).sort((a, b) => b.confidence - a.confidence).slice(0, 3)
    if (items.length) result.push({ field: f, items })
  }
  return result
})

// ── AI 推荐指标：候选列表（已由 view 层取前 3）──────────────────────────
const metricCandidates = computed(() => props.metricRecommend.data?.candidates ?? [])

</script>

<style lang="scss" scoped>
.entity-detail-header { display: flex; align-items: flex-start; gap: 12px; margin-bottom: 16px; padding-bottom: 14px; border-bottom: 1px solid #E5E7EB; }

/* 兜底：naive 组件（NResult/NEmpty）文字强制深色，避免黑字看不见 */
:deep(.n-result__title) { color: #111827; }
:deep(.n-result__description) { color: #6B7280; }
:deep(.n-empty__description) { color: #9CA3AF; }

.entity-detail-raw { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; color: #2563EB; font-weight: 700; margin-bottom: 4px; }
.entity-detail-biz-wrap { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.entity-detail-biz-input { border: 1px solid transparent; border-radius: 8px; padding: 5px 10px; font-size: 16px; font-weight: 700; font-family: inherit; color: #111827; background: transparent; flex: 0 1 auto; max-width: 320px; min-width: 160px; transition: 0.12s;
  &:hover { border-color: #E5E7EB; background: #FFFFFF; }
  &:focus { outline: none; border-color: #2563EB; background: #F3F4F6; box-shadow: 0 0 0 2px rgba(181, 122, 78,0.07); }
  &::placeholder { color: #2563EB; font-weight: 400; font-style: italic; font-size: 14px; }
}
.alias-inline { display: flex; align-items: center; gap: 6px; flex: 1; min-width: 200px; }
.al-lbl { font-size: 10px; font-weight: 700; color: #9CA3AF; text-transform: uppercase; letter-spacing: 0.05em; white-space: nowrap; }
.alias-input { border: 1px solid transparent; border-radius: 6px; padding: 3px 7px; font-size: 12px; font-weight: 700; font-family: inherit; color: #111827; background: transparent; flex: 1; min-width: 80px; transition: 0.12s;
  &:hover { border-color: #E5E7EB; background: #FFFFFF; }
  &:focus { outline: none; border-color: #2563EB; background: #F3F4F6; box-shadow: 0 0 0 2px rgba(181, 122, 78,0.07); }
  &::placeholder { color: #2563EB; font-weight: 400; font-style: italic; }
}

.detail-tabs { display: flex; gap: 0; border-bottom: 1px solid #E5E7EB; margin-bottom: 14px; margin-top: 4px; }
.dtab { padding: 6px 13px; font-size: 11px; font-weight: 700; color: #9CA3AF; cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -1px; transition: 0.12s;
  &:hover { color: #111827; }
  &.active { color: #2563EB; border-bottom-color: #2563EB; }
}
.dtab-cnt { display: inline-block; margin-left: 4px; font-size: 9px; font-weight: 700; color: #9CA3AF; background: rgba(46,46,46,0.06); padding: 1px 5px; border-radius: 8px; line-height: 1.4; }

.field-sub-table { width: 100%; border-collapse: collapse; font-size: 11px; margin-top: 10px; }
.field-sub-table th { padding: 6px 10px; font-size: 10px; font-weight: 700; color: #9CA3AF; text-transform: uppercase; border-bottom: 1px solid #E5E7EB; text-align: left; }
.field-sub-table td { padding: 6px 10px; border-bottom: 1px solid #EFEAE3; }
.field-sub-table tr:last-child td { border-bottom: none; }
.f-name { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; font-weight: 700; color: #2563EB; }
.f-type { font-family: 'SF Mono', Menlo, monospace; font-size: 10px; color: #9CA3AF; }
.f-dash { font-size: 10px; color: #9CA3AF; }
.sample-cell { font-family: 'SF Mono', Menlo, monospace; font-size: 10px; color: #2563EB; max-width: 100px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.field-syn-chips { display: flex; gap: 4px; flex-wrap: wrap; }
.field-syn-chip { font-size: 10px; padding: 1px 6px; border-radius: 4px; border: 1px solid rgba(166, 106, 46,0.35); color: #2563EB; background: rgba(166, 106, 46,0.07); white-space: nowrap;
  &.locked { border-color: #E5E7EB; color: #9CA3AF; background: transparent; }
}
.field-biz-input { border: 1px solid transparent; border-radius: 5px; padding: 3px 6px; font-size: 11px; font-weight: 600; font-family: inherit; color: #111827; background: transparent; width: 110px; transition: 0.12s;
  &:hover { border-color: #E5E7EB; background: #FFFFFF; }
  &:focus { outline: none; border-color: #2563EB; background: #F3F4F6; }
  &::placeholder { color: #2563EB; font-weight: 400; font-style: italic; }
}

.fbadge { font-size: 9px; font-weight: 700; padding: 2px 6px; border-radius: 4px; display: inline-block;
  &.ok { background: rgba(181, 122, 78,0.1); color: #2563EB; }
  &.ai { background: rgba(166, 106, 46,0.12); color: #2563EB; }
  &.none { background: rgba(100,116,139,0.1); color: #9CA3AF; }
  &.neutral { background: rgba(46,46,46,0.05); color: #9CA3AF; }
}

.preview-wrap { overflow-x: auto; border: 1px solid #E5E7EB; border-radius: 10px; background: #FFFFFF; }
.preview-table { width: 100%; border-collapse: collapse; font-size: 11px; font-family: 'SF Mono', Menlo, monospace; white-space: nowrap; }
.preview-table th { padding: 7px 12px; font-size: 10px; font-weight: 700; color: #9CA3AF; background: rgba(46,46,46,0.02); border-bottom: 1px solid #E5E7EB; text-align: left; font-family: system-ui, sans-serif; }
.preview-table td { padding: 6px 12px; border-bottom: 1px solid #FFFFFF; color: #6B7280; }
.preview-table tr:last-child td { border-bottom: none; }
.preview-row-num { color: #9CA3AF; font-size: 10px; user-select: none; text-align: right; padding-right: 8px; }
.preview-null { color: #9CA3AF; font-style: italic; font-size: 10px; }

.entity-detail-empty { display: flex; align-items: center; justify-content: center; height: 100%; min-height: 300px; font-size: 13px; color: #9CA3AF; }
.no-field { font-size: 11px; color: #9CA3AF; padding: 8px 0; }

/* 指标待确认提示条 */
.metric-pending-bar { display: flex; align-items: center; gap: 8px; width: 100%; margin-bottom: 12px; padding: 8px 12px; border: 1px solid rgba(166,106,46,0.3); border-radius: 8px; background: rgba(166,106,46,0.06); cursor: pointer; font-family: inherit; transition: 0.12s;
  &:hover { background: rgba(166,106,46,0.12); border-color: #2563EB; }
}
.mpb-ico { color: #2563EB; font-size: 12px; flex: none; }
.mpb-text { flex: 1; text-align: left; font-size: 12px; font-weight: 700; color: #2563EB; }
.mpb-arrow { color: #2563EB; font-size: 13px; font-weight: 700; flex: none; }

/* AI 推荐区 */
.recommend-block { margin: 10px 0 14px; padding: 12px 14px; border: 1px solid rgba(181, 122, 78, 0.18); border-radius: 10px; background: rgba(181, 122, 78, 0.04); }
.recommend-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-bottom: 8px; }
.recommend-title { display: flex; align-items: center; gap: 6px; min-width: 0; }
.recommend-ico { color: #2563EB; font-size: 13px; flex: none; }
.recommend-title > span:nth-child(2) { font-size: 12px; font-weight: 700; color: #111827; }
.recommend-sub { font-size: 10px; color: #9CA3AF; font-weight: 400; margin-left: 4px; }
.recommend-trigger { flex: none; padding: 4px 12px; border-radius: 6px; border: 1px solid #2563EB; background: #2563EB; color: #FFFFFF; font-size: 11px; font-weight: 700; cursor: pointer; transition: 0.12s; font-family: inherit;
  &:hover:not(:disabled) { background: #2563EB; border-color: #2563EB; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}
.recommend-body { padding-top: 4px; }
.recommend-empty { font-size: 11px; color: #9CA3AF; padding: 4px 0; }
.recommend-list { display: flex; flex-direction: column; gap: 8px; }
.recommend-field { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.recommend-field-name { font-family: 'SF Mono', Menlo, monospace; font-size: 10px; font-weight: 700; color: #2563EB; min-width: 90px; }
.recommend-chip { display: inline-flex; align-items: center; gap: 5px; padding: 3px 8px; border-radius: 6px; border: 1px solid rgba(181, 122, 78, 0.3); background: #FFFFFF; cursor: pointer; transition: 0.12s; font-size: 11px;
  &:hover { border-color: #2563EB; background: rgba(181, 122, 78, 0.08); }
}
.recommend-chip-biz { color: #111827; font-weight: 600; }
.recommend-chip-conf { font-size: 9px; color: #2563EB; font-weight: 700; padding: 1px 4px; border-radius: 3px; background: rgba(166, 106, 46, 0.1); }
.recommend-chip-adopt { font-size: 9px; color: #9CA3AF; opacity: 0; transition: 0.12s; }
.recommend-chip:hover .recommend-chip-adopt { opacity: 1; color: #2563EB; }

/* 指标卡片 */
.metric-cards { display: flex; flex-direction: column; gap: 8px; }
.metric-card { padding: 8px 10px; border: 1px solid #E5E7EB; border-radius: 8px; background: #FFFFFF; }
.metric-card-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 5px; }
.metric-name { font-size: 12px; font-weight: 700; color: #111827; }
.metric-conf { font-size: 10px; font-weight: 700; color: #2563EB; padding: 1px 5px; border-radius: 3px; background: rgba(166, 106, 46, 0.1); }
.metric-card-meta { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 4px; }
.metric-tag { font-size: 10px; color: #6B7280; }
.metric-card-calc { font-size: 10px; color: #9CA3AF; code { font-family: 'SF Mono', Menlo, monospace; color: #2563EB; } }
.metric-card-actions { display: flex; gap: 6px; margin-top: 8px; }
.metric-act { padding: 3px 10px; border-radius: 5px; border: 1px solid; font-size: 10px; font-weight: 700; cursor: pointer; font-family: inherit; transition: 0.12s;
  &.confirm { border-color: #2563EB; background: transparent; color: #2563EB; &:hover { background: #2563EB; color: #FFFFFF; } }
  &.reject { border-color: #DC2626; background: transparent; color: #DC2626; &:hover { background: #DC2626; color: #FFFFFF; } }
}

</style>
