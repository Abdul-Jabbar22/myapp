<script setup lang="ts">
import { ref } from 'vue';
import AuthCard from '@/features/auth/components/AuthCard.vue';
import { api } from '@/shared/api/api';

const emit = defineEmits(['activated']);

const code = ref('');
const error = ref('');

async function submit() {
  error.value = '';
  try {
    await api.activate(code.value.trim());
    emit('activated');
  } catch (e) {
    error.value = String(e);
  }
}
</script>

<template>
  <AuthCard eyebrow="MYERP ACTIVATION" title="Activate MyERP" text="Ask your developer to enter the key for this installation.">
    <form @submit.prevent="submit">
      <label>Developer key</label>
      <input v-model="code" type="password" required autocomplete="off" />
      <div v-if="error" class="error-banner auth-error">{{ error }}</div>
      <button class="btn btn-primary auth-submit">Activate</button>
    </form>
  </AuthCard>
</template>
