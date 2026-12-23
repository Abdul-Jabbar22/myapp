// Generic list + modal-form logic used by every table-based module.
//
// config   - module definition (see features/<name>/config.ts)
// adapter  - optional overrides for modules that do not use the generic record API:
//   list()                    -> Promise<rows>
//   save(payload)             -> Promise
//   remove(row)               -> Promise
//   initialForm(row | null)   -> Promise<object> | object   (values shown in the modal)
//   toPayload(form, editing)  -> object                     (values sent to save)
import { computed, ref } from 'vue';
import { api } from '@/shared/api/api';
import type { ModuleConfig, Row } from '@/shared/types';
import { useToast } from './useToast';

export interface CrudAdapter {
  list?: () => PromiseLike<Row[]>;
  save?: (payload: Row) => PromiseLike<unknown>;
  remove?: (row: Row) => PromiseLike<unknown>;
  initialForm?: (row: Row | null) => Row | Promise<Row>;
  toPayload?: (form: Row, editing: Row | null) => Row;
}

export function useCrud(config: ModuleConfig, adapter: CrudAdapter = {}) {
  const { notify } = useToast();
  const table = config.apiTable ?? config.key;

  const rows = ref<Row[]>([]);
  const loading = ref(false);
  const error = ref('');
  const search = ref('');

  const modalOpen = ref(false);
  const editing = ref<Row | null>(null);
  const form = ref<Row>({});

  const filteredRows = computed(() => {
    const q = search.value.trim().toLowerCase();
    if (!q) return rows.value;
    return rows.value.filter((r) => (config.search || []).some((k) => String(r[k] ?? '').toLowerCase().includes(q)));
  });

  const list = adapter.list ?? (() => api.listRecords(table));
  const saveRow = adapter.save ?? ((payload: Row) => api.saveRecord(table, payload));
  const removeRow = adapter.remove ?? ((row: Row) => api.deleteRecord(table, Number(row.id)));

  function defaultForm(row: Row | null): Row {
    if (row) return { ...row };
    const values: Row = {};
    for (const field of config.fields) {
      if (field[0].includes('date')) values[field[0]] = new Date().toISOString().slice(0, 10);
    }
    return { ...values, ...(config.defaults || {}) };
  }

  function defaultPayload(values: Row, row: Row | null): Row {
    return { ...values, ...(row ? { id: row.id } : {}) };
  }

  async function load() {
    loading.value = true;
    error.value = '';
    try {
      rows.value = await list();
    } catch (e) {
      error.value = String(e);
    } finally {
      loading.value = false;
    }
  }

  async function openNew() {
    editing.value = null;
    try {
      form.value = await (adapter.initialForm ?? defaultForm)(null);
      modalOpen.value = true;
    } catch (e) {
      error.value = String(e);
    }
  }

  async function openEdit(row: Row) {
    editing.value = row;
    try {
      form.value = await (adapter.initialForm ?? defaultForm)(row);
      modalOpen.value = true;
    } catch (e) {
      error.value = String(e);
    }
  }

  function closeModal() {
    modalOpen.value = false;
  }

  async function submit(values: Row) {
    try {
      const payload = (adapter.toPayload ?? defaultPayload)(values, editing.value);
      await saveRow(payload);
      modalOpen.value = false;
      await load();
      notify('Record saved successfully');
    } catch (e) {
      error.value = String(e);
    }
  }

  async function remove(row: Row) {
    if (!confirm(config.deleteConfirm || 'Delete this record? This action cannot be undone.')) return;
    try {
      await removeRow(row);
      await load();
      notify('Record deleted');
    } catch (e) {
      error.value = String(e);
    }
  }

  return {
    rows, filteredRows, loading, error, search,
    modalOpen, editing, form,
    load, openNew, openEdit, closeModal, submit, remove,
  };
}
