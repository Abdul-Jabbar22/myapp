<script setup lang="ts">
// Application shell: authentication gates, sidebar/topbar layout and the active module view.
// Module logic lives in src/features/<name>/, shared code in src/shared.
import { computed, onMounted, ref, watch } from 'vue';
import AppSidebar from '@/shared/components/AppSidebar.vue';
import AppFooter from '@/shared/components/AppFooter.vue';
import AppTopbar from '@/shared/components/AppTopbar.vue';
import ActivationView from '@/features/auth/views/ActivationView.vue';
import { api } from '@/shared/api/api';
import LoginView from '@/features/auth/views/LoginView.vue';
import SetupAdminView from '@/features/auth/views/SetupAdminView.vue';
import ChangePasswordView from '@/features/auth/views/ChangePasswordView.vue';
import { registry } from './registry';
import { useAuth } from '@/features/auth/useAuth';
import { useNav } from './useNav';
import { useTheme } from '@/shared/composables/useTheme';
import { useToast } from '@/shared/composables/useToast';
import { useLocalBackup } from '@/shared/composables/useLocalBackup';

const { authUser, setupRequired, passwordGate, init, signOut } = useAuth();
const { active, expandedGroups, visibleNav, go, toggleGroup, openWorkspace, reset } = useNav();
const { theme, resolvedTheme, sidebarCollapsed, zoomLevel, adjustZoom, toggleSidebar, cycleTheme } = useTheme();
const { toast } = useToast();
const { backupDatabase } = useLocalBackup();

// Unknown keys fall back to the dashboard.
const entry = computed(() => registry[active.value] || registry.dashboard);
const pageTitle = computed(() => entry.value.config?.title || '');

async function handleSignOut() {
  await signOut();
  reset();
}

// Once a user is fully signed in (and past the password gate), open their first allowed module.
watch(
  () => [authUser.value, passwordGate.value],
  ([user, gate]) => {
    if (user && !gate) openWorkspace();
  },
);

// Activation is checked first; sign-in is shown only on an activated PC.
const activation = ref<Record<string, any> | null>(null);
async function checkActivation() {
  activation.value = await api.activationStatus();
}

onMounted(async () => {
  await checkActivation();
  await api.logout();
  await init();
});
</script>

<template>
  <ActivationView v-if="activation && !activation.activated" @activated="checkActivation" />
  <SetupAdminView v-else-if="activation && !authUser && setupRequired" />
  <LoginView v-else-if="activation && !authUser" />
  <ChangePasswordView v-else-if="passwordGate" />

  <div v-else-if="activation" :class="['app-shell', 'theme-' + resolvedTheme]" :style="{ zoom: zoomLevel }">
    <AppSidebar
      :nav="visibleNav"
      :active="active"
      :collapsed="sidebarCollapsed"
      :auth-user="authUser!"
      :expanded-groups="expandedGroups"
      @toggle-sidebar="toggleSidebar"
      @toggle-group="toggleGroup"
      @navigate="go"
      @backup="backupDatabase"
      @sign-out="handleSignOut"
    />
    <main class="main-area">
      <AppTopbar
        :active="active"
        :page-title="pageTitle"
        :theme="theme"
        :auth-user="authUser!"
        :zoom="zoomLevel"
        @cycle-theme="cycleTheme"
        @zoom-out="adjustZoom(-0.05)"
        @zoom-in="adjustZoom(0.05)"
      />
      <div class="page-content">
        <!-- The key remounts the view on navigation, so each module reloads its own data. -->
        <component :is="entry.view" :key="active" v-bind="entry.props || {}" />
      </div>
      <AppFooter />
    </main>
    <Transition><div v-if="toast" class="toast">✓ &nbsp; {{ toast }}</div></Transition>
  </div>
</template>
