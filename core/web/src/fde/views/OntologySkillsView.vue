<script setup lang="ts">
import { computed, inject } from 'vue'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'
import SkillBoundaryStudio from '../components/logic-review/SkillBoundaryStudio.vue'
import { groupScope } from '../api/groups.api'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const resourceCounts = inject(resourceCountsKey, {})

const requestedSkillId = computed(() => String(route.query.skill_id || ''))
const requestedSkillVersion = computed(() => String(route.query.version || ''))
const scopeQuery = computed(() => {
  const s = groupScope(route.query)
  const params = new URLSearchParams()
  if (s.scope) params.set('scope', s.scope)
  if (s.workspace_id) params.set('workspace_id', s.workspace_id)
  if (route.query.group) params.set('group', String(route.query.group))
  const qs = params.toString()
  return qs ? `?${qs}` : ''
})

function onCountsChanged(total: number) {
  resourceCounts.skills = total
}

function onSelectSkillRoute(skillId: string, version?: string) {
  const nextQuery: LocationQueryRaw = { ...route.query }
  if (skillId) {
    nextQuery.skill_id = skillId
    if (version) nextQuery.version = version
    else delete nextQuery.version
  } else {
    delete nextQuery.skill_id
    delete nextQuery.version
  }
  void router.replace({ query: nextQuery })
}

function openBoundFunction(fnId?: string, fnVersion?: string, implKind?: string) {
  const nextQuery: LocationQueryRaw = { ...context.value }
  if (fnId) nextQuery.function_id = fnId
  if (fnVersion) nextQuery.version = fnVersion
  if (!implKind || implKind === 'aip_logic') {
    nextQuery.studio = 'aip-logic'
  }
  void router.push({
    name: 'CognitiveFunctions',
    query: nextQuery
  })
}
</script>

<template>
  <div class="skills-view-host">
    <SkillBoundaryStudio
      embedded
      :selected-skill-id="requestedSkillId"
      :selected-skill-version="requestedSkillVersion"
      :scope-query="scopeQuery"
      @select-skill="onSelectSkillRoute"
      @open-logic="openBoundFunction"
      @counts-changed="onCountsChanged"
    />
  </div>
</template>

<style scoped>
.skills-view-host {
  padding: 0;
  min-width: 0;
}
</style>
