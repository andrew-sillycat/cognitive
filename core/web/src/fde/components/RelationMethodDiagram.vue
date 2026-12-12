<template>
  <svg viewBox="0 0 132 48" width="132" height="48" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
    <g v-for="x in [1, 103]" :key="x" :transform="'translate(' + x + ',7)'">
      <rect width="28" height="34" rx="4" fill="var(--panel)"/>
      <path d="M0 9H28 M6 22H22 M6 28H18" opacity=".55"/>
      <path d="M6 15H22" stroke-width="3"/>
    </g>
    <path v-if="method === 'foreign_key'" d="M29 22H103 M96 17L102 22L96 27"/>
    <g v-else-if="method === 'join_table'">
      <path d="M29 22H41V12H50 M103 22H91V36H82"/>
      <rect x="50" y="5" width="32" height="38" rx="3" fill="var(--panel)"/>
      <path d="M66 5V43 M50 17H82 M50 30H82" opacity=".55"/>
      <path d="M54 11H62 M70 36H78" stroke-width="3"/>
    </g>
    <g v-else>
      <path d="M29 22H50 M82 22H103 M36 17L30 22L36 27 M96 17L102 22L96 27"/>
      <path d="M66 6L82 15V32L66 42L50 32V15Z M50 15L66 24L82 15 M66 24V42" stroke-linejoin="round"/>
    </g>
  </svg>
</template>

<script setup lang="ts">
import type { LinkMethod } from '../composables/relationDesign'
defineProps<{ method: LinkMethod }>()
</script>
