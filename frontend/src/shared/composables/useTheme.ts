// Theme, zoom and sidebar-collapse preferences, persisted in localStorage (singleton state).
import { computed, ref } from 'vue';

export type Theme = 'light' | 'dark' | 'system';

const theme = ref((localStorage.getItem('myerp-theme') || 'system') as Theme);
const sidebarCollapsed = ref(localStorage.getItem('myerp-sidebar-collapsed') === 'true');
const zoomLevel = ref(Number(localStorage.getItem('myerp-zoom') || 1));

const resolvedTheme = computed(() =>
  theme.value === 'system'
    ? (window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
    : theme.value,
);

function adjustZoom(delta: number) {
  zoomLevel.value = Math.min(1.2, Math.max(0.8, Math.round((zoomLevel.value + delta) * 100) / 100));
  localStorage.setItem('myerp-zoom', String(zoomLevel.value));
}

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value;
  localStorage.setItem('myerp-sidebar-collapsed', String(sidebarCollapsed.value));
}

function cycleTheme() {
  theme.value = theme.value === 'light' ? 'dark' : theme.value === 'dark' ? 'system' : 'light';
  localStorage.setItem('myerp-theme', theme.value);
}

export function useTheme() {
  return { theme, resolvedTheme, sidebarCollapsed, zoomLevel, adjustZoom, toggleSidebar, cycleTheme };
}
