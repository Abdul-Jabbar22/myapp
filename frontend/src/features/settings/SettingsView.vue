<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { api } from '@/shared/api/api';
import { useAuth } from '@/features/auth/useAuth';
import { useProfile } from '@/shared/composables/useProfile';

const { profile, loadProfile } = useProfile();
const { can } = useAuth();
const form = reactive({ ...profile });
const message = ref('');

// Pictures are resized before saving so the database stays small.
async function pick(event: Event, key: 'avatar' | 'business_logo') {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (!file) return;
  try {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, 256 / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    canvas.getContext('2d')!.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    form[key] = canvas.toDataURL('image/png');
  } catch {
    message.value = 'This file is not a supported picture.';
  }
}

async function save(action: () => PromiseLike<unknown>) {
  message.value = '';
  try {
    await action();
    await loadProfile();
    message.value = 'Profile saved.';
  } catch (e) {
    message.value = String(e);
  }
}

const saveMine = () => save(() => api.saveMyProfile(form.user_name, form.avatar));
const saveBusiness = () => save(() => api.saveBusinessProfile(form.business_name, form.business_address, form.business_phone, form.business_logo));

onMounted(async () => {
  await loadProfile();
  Object.assign(form, profile);
});

const card = 'grid content-start gap-3 rounded-2xl border border-solid border-slate-200 bg-white p-5 dark:border-slate-700 dark:bg-slate-800';
const field = 'box-border w-full rounded-lg border border-solid border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
</script>

<template>
  <div class="grid gap-4 text-slate-800 dark:text-slate-100 lg:grid-cols-2">
    <p v-if="message" class="m-0 rounded-lg bg-indigo-100 px-3 py-2 text-sm text-indigo-900 lg:col-span-2">{{ message }}</p>

    <form v-if="can('users', 'edit')" :class="card" @submit.prevent="saveBusiness">
      <h3 class="m-0">Company profile</h3>
      <img v-if="form.business_logo" :src="form.business_logo" alt="Company logo" class="h-20 w-20 rounded-xl object-contain" />
      <label>Company logo<input type="file" accept="image/png,image/jpeg" :class="field" @change="pick($event, 'business_logo')" /></label>
      <label>Company name<input v-model="form.business_name" :class="field" required /></label>
      <label>Address<input v-model="form.business_address" :class="field" /></label>
      <label>Phone<input v-model="form.business_phone" :class="field" /></label>
      <button class="btn btn-primary">Save company</button>
    </form>

    <form :class="card" @submit.prevent="saveMine">
      <h3 class="m-0">My profile</h3>
      <img v-if="form.avatar" :src="form.avatar" alt="Profile picture" class="h-20 w-20 rounded-full object-cover" />
      <label>Picture<input type="file" accept="image/png,image/jpeg" :class="field" @change="pick($event, 'avatar')" /></label>
      <label>Name<input v-model="form.user_name" :class="field" required /></label>
      <button class="btn btn-primary">Save profile</button>
    </form>
  </div>
</template>
