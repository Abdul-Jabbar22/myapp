<script setup>
// Shared placeholder for the accounting reports that are not implemented yet.
import PageHeading from '../../components/PageHeading.vue';

defineProps({
  config: { type: Object, required: true },
});
</script>

<template>
  <PageHeading eyebrow="ACCOUNTING" :title="config.title" :subtitle="config.subtitle" />
  <div class="quick-card report-deferred">
    <span class="metric-icon blue">◷</span>
    <h2>Advanced accounting reports are deferred</h2>
    <p>This section is reserved for the complete ledger and financial statements. It is intentionally not presenting incomplete or misleading figures.</p>
  </div>
</template>
