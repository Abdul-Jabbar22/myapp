<script setup>
import { onMounted as onProfileMounted } from 'vue';
import { useProfile } from '../stores/useProfile';
const { profile, loadProfile } = useProfile();
onProfileMounted(() => loadProfile().catch(() => {}));
import { computed } from 'vue';
const props = defineProps({
  active: { type: String, default: 'dashboard' },
  pageTitle: { type: String, default: '' },
  theme: { type: String, default: 'system' },
  authUser: { type: Object, default: () => ({}) },
  zoom: { type: Number, default: 1 },
});
const emit = defineEmits(['cycle-theme', 'zoom-out', 'zoom-in']);
const dateLabel = computed(() => new Date().toLocaleDateString('en-PK', { weekday: 'short', day: '2-digit', month: 'short', year: 'numeric' }));
const themeLabel = computed(() => props.theme === 'light' ? '☀ Light' : props.theme === 'dark' ? '☾ Dark' : '◐ System');
</script>

<template>
  <header class="topbar">
    <div class="crumb">Workspace <span>/</span> <b>{{ active === 'dashboard' ? 'Overview' : pageTitle }}</b></div>
    <div class="top-actions">
      <div class="zoom-controls" aria-label="Screen zoom"><button @click="emit('zoom-out')" title="Zoom out">A−</button><span>{{Math.round(zoom*100)}}%</span><button @click="emit('zoom-in')" title="Zoom in">A+</button></div>
      <button class="theme-toggle" @click="emit('cycle-theme')" :title="'Theme: ' + theme">{{ themeLabel }}</button>
      <span class="today">{{ dateLabel }}</span>
      <div class="top-avatar" :title="authUser?.name || 'User'"><img v-if="profile.avatar" :src="profile.avatar" alt="" style="width:100%;height:100%;border-radius:inherit;object-fit:cover" /><template v-else>{{ (authUser?.name || 'U').slice(0, 2).toUpperCase() }}</template></div>
    </div>
  </header>
</template>
