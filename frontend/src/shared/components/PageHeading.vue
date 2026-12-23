<script setup lang="ts">
defineProps<{ eyebrow?: string; title: string; subtitle?: string }>();
</script>

<template>
  <div class="page-heading">
    <div>
      <div v-if="eyebrow" class="eyebrow">{{ eyebrow }}</div>
      <h1><slot name="title">{{ title }}</slot></h1>
      <p v-if="subtitle">{{ subtitle }}</p>
    </div>
    <div class="heading-actions"><slot name="actions" /></div>
  </div>
</template>
