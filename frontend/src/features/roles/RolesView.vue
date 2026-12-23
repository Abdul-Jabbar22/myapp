<script setup lang="ts">
import { ref } from 'vue';
import config from './config';
import CrudPage from '@/shared/components/CrudPage.vue';
import { useCrud } from '@/shared/composables/useCrud';
import { api } from '@/shared/api/api';
import type { Row } from '@/shared/types';

const permissionOptions = ref<Row[]>([]);
const selectedPermissions = ref<string[]>([]);

const crud = useCrud(config, {
  list: async () => {
    const roles = await api.listRoles();
    permissionOptions.value = await api.listPermissions();
    return roles;
  },
  save: (payload: Row) => api.saveRole(payload, selectedPermissions.value),
  remove: (row: Row) => api.deleteRole(Number(row.id)),
  async initialForm(row: Row | null) {
    selectedPermissions.value = row ? await api.getRolePermissions(Number(row.id)) : [];
    return row ? { ...row } : {};
  },
});

// System roles cannot be edited or deleted.
const isEditable = (row: Row) => !row.is_system;
</script>

<template>
  <CrudPage :config="config" :crud="crud" :can-add="() => true" :can-edit="isEditable" :can-delete="isEditable">
    <template #modal-extra="{ editing }">
      <div class="permission-editor">
        <h3>Module permissions</h3>
        <p>Select the actions this role is allowed to perform.</p>
        <div class="permission-grid">
          <label v-for="permission in permissionOptions" :key="permission.code">
            <input v-model="selectedPermissions" type="checkbox" :value="permission.code" :disabled="editing?.is_system" />
            <span>{{ permission.module }} <small>{{ permission.action }}</small></span>
          </label>
        </div>
      </div>
    </template>
  </CrudPage>
</template>
