<script setup>
// Application shell: authentication gates, sidebar/topbar layout and the active module view.
// Module logic lives in src/modules/<name>/, shared logic in src/stores, src/composables and src/core.
import { computed, onMounted, ref, watch } from 'vue';
import AppSidebar from './components/AppSidebar.vue';
import AppFooter from './components/AppFooter.vue';
import AppTopbar from './components/AppTopbar.vue';
import ActivationView from './views/auth/ActivationView.vue';
import { api } from './core/api';
import LoginView from './views/auth/LoginView.vue';
import SetupAdminView from './views/auth/SetupAdminView.vue';
import ChangePasswordView from './views/auth/ChangePasswordView.vue';
import { registry } from './modules/registry';
import { useAuth } from './stores/useAuth';
import { useNav } from './stores/useNav';
import { useTheme } from './stores/useTheme';
import { useToast } from './stores/useToast';
import { useLocalBackup } from './composables/useLocalBackup';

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
const activation = ref(null);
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
      :auth-user="authUser"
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
        :auth-user="authUser"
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
