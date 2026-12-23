<script setup lang="ts">
import { computed } from 'vue';
import type { Row } from '@/shared/types';
import { displayValue, fmt, label, visibleKeys } from '@/shared/utils/format';

// canEdit / canDelete are called per row; return false to hide the button.
const props = withDefaults(
  defineProps<{
    rows?: Row[];
    canEdit?: (row: Row) => boolean;
    canDelete?: (row: Row) => boolean;
    readOnly?: boolean;
  }>(),
  { rows: () => [], canEdit: () => true, canDelete: () => true },
);
const emit = defineEmits(['edit', 'delete']);

const keys = computed(() => visibleKeys(props.rows));
const statusClass = (value: unknown) => String(value).toLowerCase().replaceAll(' ', '-');
</script>

<template>
  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th v-for="key in keys" :key="key">{{ label(key) }}</th>
          <th class="actions-col no-print">Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.id">
          <td v-for="key in keys" :key="key">
            <span v-if="key === 'status'" :class="['status-pill', statusClass(row[key])]">{{ fmt(row[key]) }}</span>
            <span v-else>{{ displayValue(key, row[key]) }}</span>
          </td>
          <td class="row-actions no-print">
            <button v-if="!readOnly && canEdit(row)" title="Edit" @click="emit('edit', row)">✎</button>
            <button v-if="!readOnly && canDelete(row)" class="delete-action" title="Delete" @click="emit('delete', row)">⌫</button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
