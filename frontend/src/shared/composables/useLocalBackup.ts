// Local database backup, shared by the sidebar button and the dashboard.
import { api } from '@/shared/api/api';
import { useToast } from './useToast';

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
