<script setup>
defineProps({
  eyebrow: { type: String, default: '' },
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
});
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
