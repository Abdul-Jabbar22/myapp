// Generic list + modal-form logic used by every table-based module.
//
// config   - module definition (see modules/<name>/config.js)
// adapter  - optional overrides for modules that do not use the generic record API:
//   list()                    -> Promise<rows>
//   save(payload)             -> Promise
//   remove(row)               -> Promise
//   initialForm(row | null)   -> Promise<object> | object   (values shown in the modal)
//   toPayload(form, editing)  -> object                     (values sent to save)
import { computed, ref } from 'vue';
import { api } from '../core/api';
import { useToast } from '../stores/useToast';

export function useCrud(config, adapter = {}) {
  const { notify } = useToast();
  const table = config.apiTable ?? config.key;

  const rows = ref([]);
  const loading = ref(false);
  const error = ref('');
  const search = ref('');

  const modalOpen = ref(false);
  const editing = ref(null);
  const form = ref({});

  const filteredRows = computed(() => {
    const q = search.value.trim().toLowerCase();
    if (!q) return rows.value;
    return rows.value.filter((r) => (config.search || []).some((k) => String(r[k] ?? '').toLowerCase().includes(q)));
  });

  const list = adapter.list ?? (() => api.listRecords(table));
  const saveRow = adapter.save ?? ((payload) => api.saveRecord(table, payload));
  const removeRow = adapter.remove ?? ((row) => api.deleteRecord(table, Number(row.id)));

  function defaultForm(row) {
    if (row) return { ...row };
    const values = {};
    for (const field of config.fields) {
      if (field[0].includes('date')) values[field[0]] = new Date().toISOString().slice(0, 10);
    }
    return { ...values, ...(config.defaults || {}) };
  }

  function defaultPayload(values, row) {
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

  async function openEdit(row) {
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

  async function submit(values) {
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

  async function remove(row) {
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
