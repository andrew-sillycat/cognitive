<template>
  <section class="business-scenarios">
    <CognitivePageHeader
      :title="t('cognitive.nav.scenarios')"
      :subtitle="t('cognitive.home.scenariosDesc')" />

    <section class="scenario-list">
      <article v-for="scenario in scenarios" :key="scenario.id" class="scenario-card">
        <span>{{ scenario.index }}</span>
        <strong>{{ scenario.label }}</strong>
      </article>
    </section>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'

const scenarios = [
  { id: 'sales_growth', index: '01', label: t('cognitive.businessTwin.salesGrowthScenario') },
  { id: 'order_fulfillment', index: '02', label: t('cognitive.businessTwin.orderFulfillmentScenario') },
  { id: 'service_policy', index: '03', label: t('cognitive.businessTwin.servicePolicyScenario') },
  { id: 'finance', index: '04', label: t('cognitive.businessTwin.financeScenario') }
]
</script>

<style lang="scss" scoped>
.business-scenarios {
  padding: var(--spacing-34);
}

.scenario-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--spacing-18);
}

.scenario-card {
  min-height: 180px;
  border: 1px solid color-mix(in srgb, var(--deepblue-8), transparent 82%);
  border-radius: var(--radius-2xl);
  padding: var(--spacing-24);
  background: color-mix(in srgb, var(--deepblue-8), transparent 94%);

  span {
    color: var(--color-text-tertiary);
    font-family: Georgia, 'Times New Roman', serif;
    font-size: var(--font-size-24);
  }

  strong {
    display: block;
    margin-top: var(--spacing-32);
    color: var(--deepblue-8);
    font-size: var(--font-size-28);
  }
}
</style>
