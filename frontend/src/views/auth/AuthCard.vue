<script setup>
// Shared full-screen card used by the sign-in, first-run setup and password screens.
import { useTheme } from '../../stores/useTheme';

defineProps({
  eyebrow: { type: String, required: true },
  title: { type: String, required: true },
  text: { type: String, default: '' },
});

const { resolvedTheme } = useTheme();
</script>

<template>
  <div :class="['auth-screen', 'theme-' + resolvedTheme]">
    <div class="auth-card">
      <div class="brand-icon auth-brand">M</div>
      <div class="eyebrow">{{ eyebrow }}</div>
      <h1>{{ title }}</h1>
      <p>{{ text }}</p>
      <slot />
    </div>
  </div>
</template>
