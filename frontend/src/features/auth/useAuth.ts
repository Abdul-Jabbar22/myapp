// Authentication state and actions (singleton state shared by every module).
import { computed, ref } from 'vue';
import { api } from '@/shared/api/api';
import type { AuthUser } from '@/shared/types';

const authUser = ref<AuthUser | null>(null);
const setupRequired = ref(false);
const passwordGate = ref(false);
const loginError = ref('');
const loginBusy = ref(false);
const loginNotice = ref('');

const permissions = computed(() => authUser.value?.permissions || []);

// Permission check in the "module.action" format. Vouchers are stored as payments.
function can(module: string, action: string) {
  const permissionModule = module === 'vouchers' ? 'payments' : module;
  return permissions.value.includes(permissionModule + '.' + action);
}

async function init() {
  try {
    setupRequired.value = await api.setupRequired();
    authUser.value = (await api.currentUser()) as AuthUser | null;
    if (authUser.value) passwordGate.value = !!authUser.value.must_change_password;
  } catch (e) {
    loginError.value = String(e);
  }
}

async function signIn(email: string, password: string) {
  loginBusy.value = true;
  loginError.value = '';
  loginNotice.value = '';
  try {
    const user = (await api.login(email, password)) as AuthUser;
    authUser.value = user;
    passwordGate.value = !!user.must_change_password;
  } catch (e) {
    loginError.value = String(e);
  } finally {
    loginBusy.value = false;
  }
}

async function createFirstAdmin({ name, email, password, confirm }: Record<'name' | 'email' | 'password' | 'confirm', string>) {
  loginError.value = '';
  if (password.length < 10) {
    loginError.value = 'Password must be at least 10 characters';
    return;
  }
  if (password !== confirm) {
    loginError.value = 'Passwords do not match';
    return;
  }
  loginBusy.value = true;
  try {
    await api.setupAdmin(name, email, password);
    setupRequired.value = false;
  } catch (e) {
    loginError.value = String(e);
    loginBusy.value = false;
    return;
  }
  loginBusy.value = false;
  // The new administrator signs in from the login page; registration does not open a session.
  loginNotice.value = 'Account created. Please sign in.';
}

async function updateInitialPassword({ current, next, confirm }: Record<'current' | 'next' | 'confirm', string>) {
  loginError.value = '';
  if (next.length < 10) {
    loginError.value = 'Password must be at least 10 characters';
    return;
  }
  if (next !== confirm) {
    loginError.value = 'New password and confirmation do not match';
    return;
  }
  try {
    await api.changePassword(current, next);
    authUser.value = (await api.currentUser()) as AuthUser | null;
    passwordGate.value = false;
  } catch (e) {
    loginError.value = String(e);
  }
}

async function signOut() {
  await api.logout();
  authUser.value = null;
  passwordGate.value = false;
}

export function useAuth() {
  return {
    authUser, setupRequired, passwordGate, loginNotice, loginError, loginBusy, permissions,
    can, init, signIn, createFirstAdmin, updateInitialPassword, signOut,
  };
}
