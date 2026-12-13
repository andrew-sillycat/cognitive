import { ref, watch } from 'vue'

export type PersonalSet = { id: string; name: string; members: string[] }

// Keep references only. The current authorized graph supplies every rendered object.
export function useExplorerLibrary(scope: string) {
  const storageKey = `cognitive.explorer.v1:${scope}`
  const stars = ref(new Set<string>())
  const recent = ref<string[]>([])
  const personal = ref<PersonalSet[]>([])
  const persistent = ref(Boolean(scope))
  const strings = (a: unknown): a is string[] => Array.isArray(a) && a.every((v) => typeof v === 'string')
  if (scope) {
    try {
      const raw = localStorage.getItem(storageKey)
      if (raw) {
        const data = JSON.parse(raw)
        if (
          !strings(data.stars) ||
          !strings(data.recent) ||
          !Array.isArray(data.personal) ||
          !data.personal.every(
            (s: PersonalSet) => s && typeof s.id === 'string' && typeof s.name === 'string' && strings(s.members),
          )
        ) {
          throw new Error('Invalid explorer library')
        }
        stars.value = new Set(data.stars)
        recent.value = data.recent.slice(0, 50)
        personal.value = data.personal
      }
    } catch {
      persistent.value = false
    }
  }
  watch(
    [stars, recent, personal],
    () => {
      if (!persistent.value) return
      try {
        localStorage.setItem(
          storageKey,
          JSON.stringify({ stars: [...stars.value], recent: recent.value, personal: personal.value }),
        )
      } catch {
        persistent.value = false
      }
    },
    { deep: true, flush: 'sync' },
  )
  return { stars, recent, personal, persistent }
}
