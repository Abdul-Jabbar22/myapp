// Data and PDF summary for the dashboard.
import { ref } from 'vue';
import { api } from '@/shared/api/api';
import type { Row } from '@/shared/types';
import { money } from '@/shared/utils/format';
import { openPdfPreview } from '@/shared/utils/pdf';
import { useAuth } from '@/features/auth/useAuth';
import { useToast } from '@/shared/composables/useToast';

export function useDashboard() {
  const { authUser } = useAuth();
  const { notify } = useToast();

  const dashboard = ref<Row>({});
  const dbPath = ref('');
  const error = ref('');

  async function load() {
    error.value = '';
    try {
      dashboard.value = await api.dashboard();
      dbPath.value = await api.databaseLocation();
    } catch (e) {
      error.value = String(e);
    }
  }

  function previewPdf() {
    try {
      const d = dashboard.value;
      const title = 'Dashboard Report';
      const status = openPdfPreview({
        title,
        userName: authUser.value?.name,
        metrics: [
          ['Total customers', d.customers ?? '—'],
          ['Total suppliers', d.suppliers ?? '—'],
          ['Products', d.products ?? '—'],
          ['Low stock alerts', d.lowStock ?? '—'],
          ['Sales this month', money(d.sales)],
          ['Purchases this month', money(d.purchases)],
          ['Accounts receivable', money(d.receivables)],
          ['Accounts payable', money(d.payables)],
        ],
      });
      notify(status === 'opened' ? `${title} opened in a separate PDF window` : 'Please allow pop-ups to open the PDF preview.');
    } catch (err) {
      error.value = `PDF export failed: ${String(err)}`;
    }
  }

  return { dashboard, dbPath, error, load, previewPdf };
}
