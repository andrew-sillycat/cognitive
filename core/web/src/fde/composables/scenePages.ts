import { computed, ref, watch, type Ref } from 'vue'

export function useScenePages<T>(items: Ref<T[]>, selected?: Ref<T | undefined>) {
  const offset = ref(0)
  const limit = ref(20)
  const page = computed(() => items.value.slice(offset.value, offset.value + limit.value))
  const list = ref<HTMLElement>()

  // A new snapshot or search starts at the first page. Resolve deep links
  // afterwards, without changing the selection when the user browses pages.
  watch(items, () => { offset.value = 0 }, { flush: 'sync' })
  if (selected) {
    watch(selected, item => {
      if (!item) return
      const index = items.value.indexOf(item)
      if (index >= 0) offset.value = Math.floor(index / limit.value) * limit.value
    })
    watch([page, selected], () => {
      const container = list.value
      const active = container?.querySelector<HTMLElement>('[aria-current="page"], [aria-pressed="true"]')
      if (!container || !active) return
      // Scroll only the list, never the editor or the page behind it.
      const box = container.getBoundingClientRect()
      const row = active.getBoundingClientRect()
      if (row.top < box.top || row.bottom > box.bottom) container.scrollTop += row.top - box.top
      if (row.left < box.left || row.right > box.right) container.scrollLeft += row.left - box.left
    }, { flush: 'post' })
  }
  return { offset, limit, page, list }
}
