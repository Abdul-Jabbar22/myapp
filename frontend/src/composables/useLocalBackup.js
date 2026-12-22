// Local database backup, shared by the sidebar button and the dashboard.
import { api } from '../core/api';
import { useToast } from '../stores/useToast';

export function useLocalBackup() {
  const { notify } = useToast();

  async function backupDatabase() {
    try {
      const path = await api.createBackup();
      notify('Backup created: ' + path);
    } catch (e) {
      notify('Backup failed: ' + String(e));
    }
  }

  return { backupDatabase };
}
