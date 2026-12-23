<script setup lang="ts">
import { onMounted as onProfileMounted } from 'vue';
import { useProfile } from '@/shared/composables/useProfile';
const { profile, loadProfile } = useProfile();
onProfileMounted(() => loadProfile().catch(() => {}));
import { computed } from 'vue';
import type { Theme } from '@/shared/composables/useTheme';
import type { AuthUser } from '@/shared/types';
const props = defineProps<{
  active: string;
  pageTitle: string;
  theme: Theme;
  authUser: AuthUser;
  zoom: number;
}>();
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
