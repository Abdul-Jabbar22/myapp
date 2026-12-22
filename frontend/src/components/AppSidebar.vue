<script setup>
import { onMounted as onProfileMounted } from 'vue';
import { useProfile } from '../stores/useProfile';
const { profile, loadProfile } = useProfile();
onProfileMounted(() => loadProfile().catch(() => {}));
defineProps({
  nav: { type: Array, default: () => [] },
  active: { type: String, default: 'dashboard' },
  collapsed: { type: Boolean, default: false },
  authUser: { type: Object, default: () => ({}) },
  expandedGroups: { type: Array, default: () => [] },
});
const emit = defineEmits(['toggle-sidebar', 'toggle-group', 'navigate', 'backup', 'sign-out']);
</script>

<template>
  <aside :class="['sidebar', { collapsed }]" aria-label="Main navigation">
    <div class="brand">
      <div class="brand-icon">M</div>
      <div class="brand-copy"><b>myERP</b><small>BUSINESS SUITE</small></div>
      <button class="sidebar-toggle" @click="emit('toggle-sidebar')" :title="collapsed ? 'Expand sidebar' : 'Collapse sidebar'" :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'">{{ collapsed ? '»' : '«' }}</button>
    </div>

    <div class="workspace">
      <div class="workspace-avatar"><img v-if="profile.business_logo" :src="profile.business_logo" alt="" style="width:100%;height:100%;border-radius:inherit;object-fit:cover" /><template v-else>{{ (authUser?.name || 'U').slice(0, 2).toUpperCase() }}</template></div>
      <div class="workspace-copy"><b>{{ profile.business_name || 'My Workspace' }}</b><small>Local business</small></div>
      <span class="chevron">⌄</span>
    </div>

    <nav class="sidebar-nav">
      <div v-for="section in nav" :key="section.group" class="nav-section">
        <button class="nav-section-toggle" @click="emit('toggle-group', section.group)" :aria-expanded="expandedGroups.includes(section.group)" :title="section.group">
          <span>{{ section.group }}</span><span class="section-chevron">{{ expandedGroups.includes(section.group) ? '−' : '+' }}</span>
        </button>
        <div v-show="expandedGroups.includes(section.group)" class="nav-items">
          <button v-for="item in section.items" :key="item[0]" :class="['nav-link', { active: active === item[0] }]" @click="emit('navigate', item[0])" :title="item[2]">
            <span class="nav-icon">{{ item[1] }}</span><span class="nav-label">{{ item[2] }}</span>
          </button>
        </div>
      </div>
    </nav>

    <div class="sidebar-bottom">
      <div class="db-status"><span class="status-dot"></span><div class="db-copy"><b>Local database</b><small>SQLite · Connected</small></div></div>
      <button class="nav-link backup-link" @click="emit('backup')" title="Backup database"><span class="nav-icon">⇧</span><span class="nav-label">Backup database</span></button>
      <div class="profile">
        <div class="profile-avatar"><img v-if="profile.avatar" :src="profile.avatar" alt="" style="width:100%;height:100%;border-radius:inherit;object-fit:cover" /><template v-else>{{ (authUser?.name || 'U').slice(0, 2).toUpperCase() }}</template></div>
        <div class="profile-copy"><b>{{ profile.user_name || authUser?.name }}</b><small>{{ authUser?.role }}</small></div>
        <button class="signout-btn" @click="emit('sign-out')" title="Sign out" aria-label="Sign out">↪</button>
      </div>
    </div>
  </aside>
</template>
