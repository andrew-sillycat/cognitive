<template>
  <select v-model="choice" required>
    <option v-if="money" value="struct:Money">Money · 金额与币种</option>
    <option v-for="item in types" :key="item" :value="item">{{ item }}</option>
    <template v-if="structs.length">
      <option value="struct">结构体 · struct</option>
      <option value="struct[]">结构体数组 · struct[]</option>
    </template>
    <option v-if="type && !types.includes(type) && type !== 'struct' && type !== 'struct[]'" :value="type">{{ type }}</option>
  </select>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { DesignStruct } from '../api/ontologyDesign.api'

const props = defineProps<{ structs: DesignStruct[]; types: string[] }>()
const type = defineModel<string>('type', { default: 'string' })
const reference = defineModel<string>('reference')
const money = computed(() => props.structs.find(s => s.builtin && s.key === 'Money'))

// The shortcut is a UI choice only. The API receives type and struct_ref separately.
const choice = computed({
  get: () => type.value === 'struct' && money.value && reference.value === money.value.key
    ? 'struct:Money' : type.value,
  set(value: string) {
    if (value === 'struct:Money' && money.value) {
      type.value = 'struct'
      reference.value = money.value.key
    } else {
      type.value = value
      reference.value = undefined
    }
  }
})
</script>
