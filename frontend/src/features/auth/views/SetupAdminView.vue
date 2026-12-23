<script setup lang="ts">
import { ref } from 'vue';
import AuthCard from '@/features/auth/components/AuthCard.vue';
import { useAuth } from '@/features/auth/useAuth';

const { loginError, loginBusy, createFirstAdmin } = useAuth();
const name = ref('');
const email = ref('');
const password = ref('');
const confirm = ref('');

async function submit() {
  await createFirstAdmin({ name: name.value, email: email.value, password: password.value, confirm: confirm.value });
  if (!loginError.value) {
    password.value = '';
    confirm.value = '';
  }
}
</script>

<template>
  <AuthCard
    eyebrow="MYERP BUSINESS SUITE"
    title="Set up your workspace"
    text="Create the first administrator account. These credentials are chosen by you and are not preconfigured."
  >
    <form @submit.prevent="submit">
      <label>Administrator name</label>
      <input v-model="name" type="text" required autocomplete="name" />
      <label>Administrator email</label>
      <input v-model="email" type="email" required autocomplete="email" />
      <label>Create password</label>
      <input v-model="password" type="password" minlength="10" required autocomplete="new-password" />
      <label>Confirm password</label>
      <input v-model="confirm" type="password" minlength="10" required autocomplete="new-password" />
      <div v-if="loginError" class="error-banner auth-error">{{ loginError }}</div>
      <button class="btn btn-primary auth-submit" :disabled="loginBusy">{{ loginBusy ? 'Creating administrator…' : 'Create administrator' }}</button>
    </form>
  </AuthCard>
</template>
