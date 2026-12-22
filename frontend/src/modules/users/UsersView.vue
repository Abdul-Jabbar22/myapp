<script setup>
import { ref } from 'vue';
import config from './config';
import CrudPage from '../../components/CrudPage.vue';
import { useCrud } from '../../composables/useCrud';
import { api } from '../../core/api';

// Role choices for the "Assigned role" select.
const roleOptions = ref([]);

const crud = useCrud(config, {
  list: () => api.listUsers(),
  save: (payload) => api.saveUser(payload),
  remove: (row) => api.deleteUser(Number(row.id)),
  async initialForm(row) {
    const roles = await api.listUserRoles();
    roleOptions.value = roles.map((r) => ({ value: r.id, label: r.name }));
    if (row) return { ...row, is_active: row.is_active ? 'Active' : 'Inactive', password: '' };
    return { is_active: 'Active', ...(roles.length ? { role_id: roles[0].id } : {}) };
  },
  toPayload(values, row) {
    const payload = { ...values, ...(row ? { id: row.id } : {}) };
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
