// State and actions of the Cloud Backup page (Google Drive, encrypted backups, schedule, restore).
import { ref } from 'vue';
import { api } from '@/shared/api/api';
import type { CloudBackupStatus, DriveBackup } from '@bindings/myerp/internal/erp/models';
import { useToast } from '@/shared/composables/useToast';

export function useCloudBackup() {
  const { notify } = useToast();

  const status = ref<Partial<CloudBackupStatus>>({});
  const backups = ref<DriveBackup[]>([]);
  const error = ref('');
  const busy = ref(false);

  const clientId = ref('');
  const clientSecret = ref('');
  const recoveryPassword = ref('');
  const restorePassword = ref('');
  const scheduleHours = ref(24);
  const scheduleEnabled = ref(true);

  async function load() {
    error.value = '';
    try {
      status.value = await api.cloudBackupStatus();
      clientId.value = status.value.client_id || '';
      scheduleHours.value = status.value.schedule_hours || 24;
      scheduleEnabled.value = !!status.value.schedule_enabled;
      backups.value = status.value.connected ? await api.listCloudBackups() : [];
    } catch (e) {
      error.value = String(e);
    }
  }

  // Runs an action with the busy flag and error banner, then refreshes the page state.
  async function run<T>(action: () => PromiseLike<T>, successMessage: string | ((result: T) => string)) {
    busy.value = true;
    error.value = '';
    try {
      const result = await action();
      await load();
      notify(typeof successMessage === 'function' ? successMessage(result) : successMessage);
    } catch (e) {
      error.value = String(e);
    } finally {
      busy.value = false;
    }
  }

  const saveGoogleConfig = () =>
    run(async () => {
      await api.configureGoogleDrive(clientId.value.trim(), clientSecret.value.trim());
      clientSecret.value = '';
    }, 'Google OAuth settings saved');

  const connectGoogle = () => run(() => api.connectGoogleDrive(), (email) => 'Connected Google account: ' + (email || 'success'));

  async function disconnectGoogle() {
    if (!confirm('Disconnect this Google account from MyERP? Existing cloud backups will remain in Google Drive.')) return;
    error.value = '';
    try {
      await api.disconnectGoogleDrive();
      await load();
      notify('Google account disconnected');
    } catch (e) {
      error.value = String(e);
    }
  }

  async function saveRecoveryPassword() {
    if (recoveryPassword.value.length < 12) {
      error.value = 'Use at least 12 characters for the recovery password';
      return;
    }
    try {
      await api.setCloudBackupRecoveryPassword(recoveryPassword.value);
      recoveryPassword.value = '';
      await load();
      notify('Recovery password saved securely on this PC. Keep a copy for restoring on a new PC.');
    } catch (e) {
      error.value = String(e);
    }
  }

  async function saveSchedule() {
    try {
      await api.setCloudBackupSchedule(Number(scheduleHours.value), scheduleEnabled.value);
      notify('Automatic backup schedule saved');
    } catch (e) {
      error.value = String(e);
    }
  }

  const runBackup = () => run(() => api.createCloudBackup(), (name) => 'Encrypted backup uploaded: ' + name);

  async function restore(file: DriveBackup) {
    if (!restorePassword.value || !confirm('Restore this backup? MyERP will first preserve the current database, then replace it with the selected backup.')) return;
    await run(async () => {
      await api.restoreCloudBackup(file.id, restorePassword.value);
      restorePassword.value = '';
    }, 'Database restored. Please sign in again if required.');
  }

  return {
    status, backups, error, busy,
    clientId, clientSecret, recoveryPassword, restorePassword, scheduleHours, scheduleEnabled,
    load, saveGoogleConfig, connectGoogle, disconnectGoogle, saveRecoveryPassword, saveSchedule, runBackup, restore,
  };
}
