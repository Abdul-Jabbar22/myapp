<script setup lang="ts">
// Standard list page: heading, search, table, empty state and add/edit modal.
// Used by every table-based module; modules only provide a config and (optionally) a customised crud.
import { onMounted } from 'vue';
import type { useCrud } from '@/shared/composables/useCrud';
import type { ModuleConfig, Row, SelectOption } from '@/shared/types';
import PageHeading from './PageHeading.vue';
import DataTable from './DataTable.vue';
import RecordModal from './RecordModal.vue';
import { useAuth } from '@/features/auth/useAuth';
import { useToast } from '@/shared/composables/useToast';
import { openPdfPreview } from '@/shared/utils/pdf';

// Defaults follow the module permissions; modules such as users/roles override them.
const props = defineProps<{
  config: ModuleConfig;
  crud: ReturnType<typeof useCrud>;
  canAdd?: () => boolean;
  canEdit?: (row: Row) => boolean;
  canDelete?: (row: Row) => boolean;
  readOnly?: boolean;
  optionSources?: Record<string, SelectOption[]>;
}>();

const { authUser, can } = useAuth();
const { notify } = useToast();
const permissionModule = props.config.permissionModule ?? props.config.key;

const addAllowed = () => (props.canAdd ? props.canAdd() : can(permissionModule, 'create'));
const editAllowed = (row: Row) => (props.canEdit ? props.canEdit(row) : can(permissionModule, 'edit'));
const deleteAllowed = (row: Row) => (props.canDelete ? props.canDelete(row) : can(permissionModule, 'delete'));
const showAdd = () => props.config.fields.length > 0 && addAllowed();

function previewPdf() {
  try {
    const title = `${props.config.title} Report`;
    const status = openPdfPreview({
      title,
      userName: authUser.value?.name,
      searchText: props.crud.search.value,
      rows: props.crud.filteredRows.value,
    });
    notify(status === 'opened' ? `${title} opened in a separate PDF window` : 'Please allow pop-ups to open the PDF preview.');
  } catch (err) {
    props.crud.error.value = `PDF export failed: ${String(err)}`;
  }
}

onMounted(props.crud.load);
</script>

<template>
  <PageHeading :eyebrow="config.eyebrow || 'MASTER DATA'" :title="config.title" :subtitle="config.subtitle">
    <template #actions>
      <button v-if="showAdd()" class="btn btn-primary" @click="crud.openNew()">＋ &nbsp; Add {{ config.singular }}</button>
    </template>
  </PageHeading>

  <div class="table-card">
    <div class="table-toolbar">
      <div class="search-box"><span>⌕</span><input v-model="crud.search.value" placeholder="Search records..." /></div>
      <div class="table-meta">
        {{ crud.filteredRows.value.length }} records
        <button class="btn btn-secondary btn-sm" @click="previewPdf">▤ &nbsp; Preview PDF</button>
        <button class="btn btn-secondary btn-sm" @click="crud.load()">↻ &nbsp; Refresh</button>
      </div>
    </div>
    <div v-if="crud.error.value" class="error-banner">{{ crud.error.value }}</div>
    <div v-if="crud.loading.value" class="empty-state">Loading records…</div>
    <div v-else-if="!crud.filteredRows.value.length" class="empty-state">
      <div class="empty-icon">▤</div>
      <b>No records found</b>
      <p>Add your first {{ config.singular!.toLowerCase() }} to get started.</p>
      <button v-if="showAdd()" class="btn btn-primary btn-sm" @click="crud.openNew()">＋ Add {{ config.singular }}</button>
    </div>
    <DataTable
      v-else
      :rows="crud.filteredRows.value"
      :read-only="readOnly"
      :can-edit="editAllowed"
      :can-delete="deleteAllowed"
      @edit="crud.openEdit"
      @delete="crud.remove"
    />
    <div class="table-footer">Showing up to 1,000 records <span>Data is stored locally on this PC.</span></div>
  </div>

  <RecordModal
    v-if="crud.modalOpen.value"
    :config="config"
    :model-value="crud.form.value"
    :editing="crud.editing.value"
    :option-sources="optionSources"
    @close="crud.closeModal()"
    @submit="crud.submit"
  >
    <template #extra="slotProps"><slot name="modal-extra" v-bind="slotProps" /></template>
  </RecordModal>
</template>
