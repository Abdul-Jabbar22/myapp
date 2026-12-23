<script setup lang="ts">
import { ref } from 'vue';
import AuthCard from '@/features/auth/components/AuthCard.vue';
import { useAuth } from '@/features/auth/useAuth';

const { loginError, updateInitialPassword } = useAuth();
const current = ref('');
const next = ref('');
const confirm = ref('');

async function submit() {
  await updateInitialPassword({ current: current.value, next: next.value, confirm: confirm.value });
  if (!loginError.value) {
    current.value = '';
    next.value = '';
    confirm.value = '';
  }
}
</script>

<template>
  <AuthCard eyebrow="SECURITY SETUP" title="Update your password" text="For security, update your password before continuing.">
    <form @submit.prevent="submit">
      <label>Current password</label>
      <input v-model="current" type="password" required autocomplete="current-password" />
      <label>New password</label>
      <input v-model="next" type="password" minlength="10" required autocomplete="new-password" />
      <label>Confirm new password</label>
      <input v-model="confirm" type="password" minlength="10" required autocomplete="new-password" />
      <div v-if="loginError" class="error-banner auth-error">{{ loginError }}</div>
      <button class="btn btn-primary auth-submit">Save password and continue</button>
    </form>
  </AuthCard>
</template>
