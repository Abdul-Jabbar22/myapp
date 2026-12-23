<script setup lang="ts">
import { ref } from 'vue';
import AuthCard from '@/features/auth/components/AuthCard.vue';
import { useAuth } from '@/features/auth/useAuth';

const { loginNotice, loginError, loginBusy, signIn } = useAuth();
const email = ref('');
const password = ref('');

async function submit() {
  await signIn(email.value, password.value);
  if (!loginError.value) password.value = '';
}
</script>

<template>
  <AuthCard eyebrow="MYERP BUSINESS SUITE" title="Welcome back" text="Sign in to continue to your workspace.">
    <form @submit.prevent="submit">
      <label>Email address</label>
      <input v-model="email" type="email" required autocomplete="username" />
      <label>Password</label>
      <input v-model="password" type="password" required autocomplete="current-password" />
      <p v-if="loginNotice">{{ loginNotice }}</p>
      <div v-if="loginError" class="error-banner auth-error">{{ loginError }}</div>
      <button class="btn btn-primary auth-submit" :disabled="loginBusy">{{ loginBusy ? 'Signing in…' : 'Sign in' }}</button>
    </form>
  </AuthCard>
</template>
