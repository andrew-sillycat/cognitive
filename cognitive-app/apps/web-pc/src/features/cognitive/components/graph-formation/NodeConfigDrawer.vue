<template>
  <NDrawer :show="!!node" width="min(520px, 90vw)" placement="right" @update:show="val => { if (!val) $emit('close') }">
    <NDrawerContent :title="drawerTitle" closable @close="$emit('close')">
      <template v-if="node">
        <!-- Source -->
        <div v-if="node.type === 'source'" class="cfg-kv-list">
          <div class="cfg-kv"><span class="cfg-k">类型</span><span class="cfg-v">{{ nodeConfig.type || '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">表名</span><span class="cfg-v mono">{{ nodeConfig.table_name || '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">行数</span><span class="cfg-v">{{ nodeConfig.row_count ?? '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">最近同步</span><span class="cfg-v">{{ nodeConfig.last_sync || '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">健康</span><span class="cfg-v">{{ nodeConfig.health || '--' }}</span></div>
        </div>

        <!-- Extract -->
        <div v-else-if="node.type === 'extract'" class="cfg-kv-list">
          <div class="cfg-kv"><span class="cfg-k">连接方式</span><span class="cfg-v">{{ nodeConfig.connection_mode || '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">抽取策略</span><span class="cfg-v">{{ nodeConfig.extract_strategy || '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">行数</span><span class="cfg-v">{{ nodeConfig.row_count ?? '--' }}</span></div>
        </div>

        <!-- Join -->
        <div v-else-if="node.type === 'join'" class="cfg-join">
          <div class="cfg-section-title">关联键</div>
          <div v-if="joinKeys.length" class="join-keys">
            <div v-for="(jk, i) in joinKeys" :key="i" class="join-key-pair">
              <span class="jk-field">{{ jk.source_a_field }}</span>
              <span class="jk-op">◇——◇</span>
              <span class="jk-field">{{ jk.source_b_field }}</span>
              <span class="jk-type">{{ jk.join_type }}</span>
            </div>
          </div>
          <div v-else class="cfg-empty">后端未供关联键配置</div>
        </div>

        <!-- Map -->
        <div v-else-if="node.type === 'map'">
          <div class="cfg-section-title">字段映射表</div>
          <FieldMapTable :field-map="fieldMapData" />
        </div>

        <!-- Load -->
        <div v-else-if="node.type === 'load'" class="cfg-kv-list">
          <div class="cfg-section-title">落图策略</div>
          <div class="load-strategies">
            <label v-for="s in loadStrategies" :key="s.value" class="load-opt">
              <input type="radio" :checked="nodeConfig.load_strategy === s.value" disabled />
              <span>
                <b>{{ s.label }}</b>
                <span class="load-desc">{{ s.desc }}</span>
              </span>
            </label>
          </div>
        </div>

        <!-- Target -->
        <div v-else-if="node.type === 'target'" class="cfg-kv-list">
          <div class="cfg-kv"><span class="cfg-k">对象类型</span><span class="cfg-v">{{ nodeConfig.target_type === 'entity' ? '实体' : '关系' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">绑定对象</span><span class="cfg-v">{{ node.label }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">实例数</span><span class="cfg-v">{{ nodeConfig.instance_count ?? '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">关系数</span><span class="cfg-v">{{ nodeConfig.relation_count ?? '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">盲区</span><span class="cfg-v">{{ nodeConfig.blind_spots ?? '--' }}</span></div>
          <div class="cfg-kv"><span class="cfg-k">上次落图</span><span class="cfg-v">{{ nodeConfig.last_load ?? '--' }}</span></div>
        </div>

        <!-- Insert slot -->
        <div v-else-if="node.type === 'insert-slot'" class="cfg-hint">
          从左侧算子库拖入 Filter 或 Dedup 算子到此插入槽。
        </div>

        <!-- Filter/Dedup -->
        <div v-else-if="node.type === 'filter' || node.type === 'dedup'" class="cfg-p2">
          <p class="cfg-p2-desc">
            {{ node.type === 'filter' ? '按条件过滤行：仅保留满足规则的记录通过。' : '按键去重合并：相同键值的行合并为一条。' }}
          </p>
          <NButton type="error" size="small" @click="$emit('remove-p2')">移除此算子</NButton>
        </div>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<script setup lang="ts">
import { NButton, NDrawer, NDrawerContent } from 'naive-ui'
import { computed } from 'vue'
import type { FieldMapEntry, JoinKeyPair } from '../../api/graphFormation.api'
import type { PipelineNode } from '../../composables/usePipelineGraph'
import FieldMapTable from './FieldMapTable.vue'

const props = defineProps<{ node: PipelineNode | null }>()
defineEmits<{ (e: 'close'): void; (e: 'remove-p2'): void }>()

const nodeConfig = computed(() => (props.node?.config ?? {}) as Record<string, unknown>)

const drawerTitle = computed(() => {
  if (!props.node) return ''
  const labels: Record<string, string> = {
    source: '数据源配置',
    extract: '抽取配置',
    join: '关联配置',
    map: '映射配置',
    load: '落图配置',
    target: '目标对象',
    'insert-slot': '插入槽',
    filter: '过滤算子',
    dedup: '去重算子'
  }
  return labels[props.node.type] || props.node.label
})

const joinKeys = computed<JoinKeyPair[]>(() => {
  const keys = nodeConfig.value.join_keys
  return Array.isArray(keys) ? keys : []
})

const fieldMapData = computed<FieldMapEntry[]>(() => {
  const fm = nodeConfig.value.field_map
  return Array.isArray(fm) ? fm : []
})

const loadStrategies = [
  { value: 'upsert', label: '增量 Upsert', desc: '按主键匹配，有则更新/无则插入' },
  { value: 'overwrite', label: '全量覆盖', desc: '清空旧数据后重新写入' },
  { value: 'archive', label: '归档旧实例', desc: '旧实例标记为归档，新数据为当前版本' }
]
</script>

<style lang="scss" scoped>
.cfg-kv-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.cfg-kv {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid var(--line-soft);
}

.cfg-k {
  font-size: 12px;
  color: var(--muted);
  font-weight: 600;
}

.cfg-v {
  font-size: 12px;
  color: var(--ink);

  &.mono {
    font-family: 'SF Mono', Menlo, monospace;
    font-size: 11px;
  }
}

.cfg-section-title {
  font-size: 12px;
  font-weight: 800;
  color: var(--ink);
  margin-bottom: 10px;
}

.cfg-empty {
  font-size: 12px;
  color: var(--faint);
  padding: 12px;
  text-align: center;
  border: 1px dashed var(--line);
  border-radius: 8px;
}

.cfg-hint {
  font-size: 12px;
  color: var(--muted);
  padding: 16px;
  text-align: center;
  border: 1px dashed var(--line);
  border-radius: 8px;
}

.cfg-join {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.join-keys {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.join-key-pair {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--paper-2);
}

.jk-field {
  font-size: 11px;
  font-family: 'SF Mono', Menlo, monospace;
  color: var(--ink);
  font-weight: 600;
}

.jk-op {
  font-size: 12px;
  color: var(--faint);
}

.jk-type {
  font-size: 10px;
  font-weight: 700;
  color: var(--graph);
  margin-left: auto;
  text-transform: uppercase;
}

.load-strategies {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.load-opt {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 8px;
  cursor: default;

  b {
    font-size: 12px;
    color: var(--ink);
    display: block;
  }

  .load-desc {
    font-size: 11px;
    color: var(--muted);
    display: block;
    margin-top: 2px;
  }
}

.cfg-p2 {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.cfg-p2-desc {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.6;
}
</style>
