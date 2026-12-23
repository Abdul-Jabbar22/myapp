<script setup lang="ts">
import { ref } from 'vue';
import config from './config';
import CrudPage from '@/shared/components/CrudPage.vue';
import { useCrud } from '@/shared/composables/useCrud';
import { api } from '@/shared/api/api';
import type { Row, SelectOption } from '@/shared/types';

// Role choices for the "Assigned role" select.
const roleOptions = ref<SelectOption[]>([]);

const crud = useCrud(config, {
  list: () => api.listUsers(),
  save: (payload: Row) => api.saveUser(payload),
  remove: (row: Row) => api.deleteUser(Number(row.id)),
  async initialForm(row: Row | null) {
    const roles = await api.listUserRoles();
    roleOptions.value = roles.map((r) => ({ value: r.id, label: String(r.name) }));
    if (row) return { ...row, is_active: row.is_active ? 'Active' : 'Inactive', password: '' };
    return { is_active: 'Active', ...(roles.length ? { role_id: roles[0].id } : {}) };
  },
  toPayload(values: Row, row: Row | null) {
    const payload: Row = { ...values, ...(row ? { id: row.id } : {}) };
    payload.is_active = payload.is_active === 'Active';
    if (!payload.password) delete payload.password;
    return payload;
  },
});
</script>

<template>
  <CrudPage
    :config="config"
    :crud="crud"
    :option-sources="{ roles: roleOptions }"
    :can-add="() => true"
    :can-edit="() => true"
    :can-delete="() => true"
  />
</template>
