// Business and user profile shared by the sidebar, top bar, receipts and settings page.
import { reactive } from 'vue';
import { api } from '@/shared/api/api';

const profile = reactive({ user_name: '', avatar: '', business_name: '', business_address: '', business_phone: '', business_logo: '' });

async function loadProfile() {
  Object.assign(profile, await api.profile());
}

export function useProfile() {
  return { profile, loadProfile };
}
