import { computed, reactive, watch } from 'vue'

export function newPageState() {
  return { offset: 0, limit: 20 }
}

// Use only for complete collections. Server-paged lists keep their existing request state.
export function useLocalList<T>(
  rows: () => readonly T[],
  filter: () => unknown,
  saved?: () => ReturnType<typeof newPageState>
) {
  const local = reactive(newPageState())
  const state = saved ?? (() => local)
  const all = computed(rows)
  const total = computed(() => all.value.length)
  const offset = computed(() => {
    const { limit, offset } = state()
    return Math.min(offset, Math.max(0, Math.ceil(total.value / limit) - 1) * limit)
  })
  watch(filter, () => { state().offset = 0 })
  // Empty lists can be transient while a draft is reloaded. Keep the saved position until data arrives.
  watch(total, n => { if (n) state().offset = offset.value })
  const items = computed(() => all.value.slice(offset.value, offset.value + state().limit))
  return {
    reveal(index: number) {
      if (index < 0 || index >= total.value) return
      const current = state()
      current.offset = Math.floor(index / current.limit) * current.limit
    },
    get items() { return items.value },
    get offset() { return offset.value },
    get controls() {
      return {
        total: total.value, offset: offset.value, limit: state().limit,
        'onUpdate:offset': (value: number) => { state().offset = value },
        'onUpdate:limit': (value: number) => { state().limit = value }
      }
    }
  }
}
