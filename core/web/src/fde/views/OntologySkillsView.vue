<script setup lang="ts">
import { computed, inject, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SkillBoundaryStudio from '../components/logic-review/SkillBoundaryStudio.vue'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const resourceCounts = inject(resourceCountsKey, {})

onMounted(() => {
  if (resourceCounts.skills === undefined) {
    resourceCounts.skills = 6
  }
})

function openAipLogic() {
  void router.push({
    name: 'CognitiveFunctions',
    query: { ...context.value, studio: 'aip-logic' }
  })
}
</script>

<template>
  <div class="skills-view-host">
    <SkillBoundaryStudio embedded @open-logic="openAipLogic" />
  </div>
</template>

<style scoped>
.skills-view-host {
  padding: 0;
  min-width: 0;
}
</style>
