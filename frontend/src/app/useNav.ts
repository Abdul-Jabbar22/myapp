// Active module and sidebar group state (singleton). Replaces a router for this desktop app.
import { computed, ref } from 'vue';
import { nav, filterNav, firstAccessibleKey } from './navigation';
import { useAuth } from '@/features/auth/useAuth';

const active = ref('dashboard');
const expandedGroups = ref(['OVERVIEW', 'SALES', 'MASTERS', 'INVENTORY', 'ACCOUNTING']);

export function useNav() {
  const { permissions } = useAuth();
  const visibleNav = computed(() => filterNav(nav, permissions.value));

  function expandGroupOf(key: string) {
    const section = visibleNav.value.find((s) => s.items.some((i) => i[0] === key));
    if (section && !expandedGroups.value.includes(section.group)) expandedGroups.value.push(section.group);
  }

  function go(key: string) {
    active.value = key;
    expandGroupOf(key);
  }

  function toggleGroup(group: string) {
    if (expandedGroups.value.includes(group)) expandedGroups.value = expandedGroups.value.filter((x) => x !== group);
    else expandedGroups.value.push(group);
  }

  // Called after sign-in: users without dashboard access land on their first allowed module.
  function openWorkspace() {
    active.value = 'dashboard';
    if (!permissions.value.includes('dashboard.view')) {
      const first = firstAccessibleKey(nav, permissions.value);
      if (first) go(first);
    }
  }

  function reset() {
    active.value = 'dashboard';
  }

  return { active, expandedGroups, visibleNav, go, toggleGroup, openWorkspace, reset };
}
