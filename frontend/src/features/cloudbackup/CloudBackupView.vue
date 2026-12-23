<script setup lang="ts">
import { onMounted } from 'vue';
import PageHeading from '@/shared/components/PageHeading.vue';
import { useCloudBackup } from './useCloudBackup';

const cb = useCloudBackup();
const { status, backups, busy } = cb;

onMounted(cb.load);
</script>

<template>
  <PageHeading eyebrow="DATA PROTECTION" title="Cloud Backup" subtitle="Encrypted backups in your own Google Drive account.">
    <template #actions>
      <button class="btn btn-primary" :disabled="busy || !status.connected || !status.recovery_password_set" @click="cb.runBackup">
        {{ busy ? 'Working…' : '⇧ Back up now' }}
      </button>
    </template>
  </PageHeading>
  <div v-if="cb.error.value" class="error-banner">{{ cb.error.value }}</div>

  <div class="finance-grid">
    <div class="finance-card">
      <div class="card-head">
        <div><h3>Google Drive connection</h3><p>Each client uses their own Google account.</p></div>
        <span class="metric-icon blue">☁</span>
      </div>
      <strong>{{ status.connected ? 'Connected' : 'Not connected' }}</strong>
      <p v-if="status.connected">{{ status.google_email }}</p>
      <p v-else>Connect to upload and restore backups.</p>
    </div>
    <div class="finance-card">
      <div class="card-head">
        <div><h3>Cloud backups</h3><p>Stored in your visible MyERP Backups Drive folder.</p></div>
        <span class="metric-icon green">▣</span>
      </div>
      <strong>{{ status.backup_count || 0 }}</strong>
      <p>Last backup: {{ status.last_backup ? new Date(status.last_backup).toLocaleString() : 'Never' }}</p>
    </div>
  </div>

  <div class="quick-card">
    <div class="card-head">
      <div>
        <h3>1. Google OAuth setup</h3>
        <p>Use a Google Cloud OAuth Desktop app client ID. The OAuth client secret is a desktop-app credential, not a confidential server secret.</p>
      </div>
    </div>
    <div class="form-grid">
      <div class="form-field wide"><label>Google OAuth Client ID</label><input v-model="cb.clientId.value" placeholder="xxxx.apps.googleusercontent.com" /></div>
      <div class="form-field wide"><label>Google OAuth Client Secret</label><input v-model="cb.clientSecret.value" type="password" placeholder="Paste client secret when first configuring" /></div>
    </div>
    <div class="modal-actions">
      <button class="btn btn-secondary" :disabled="busy" @click="cb.saveGoogleConfig">Save OAuth settings</button>
      <button class="btn btn-primary" :disabled="busy || !status.configured" @click="cb.connectGoogle">Connect Google account</button>
      <button v-if="status.connected" class="btn btn-secondary" @click="cb.disconnectGoogle">Disconnect</button>
    </div>
  </div>

  <div class="quick-card">
    <div class="card-head">
      <div>
        <h3>2. Backup encryption &amp; recovery</h3>
        <p>Choose a recovery password and keep it somewhere safe. It is required to restore backups on a replacement PC. MyERP stores it locally using Windows DPAPI protection.</p>
      </div>
    </div>
    <div class="form-field">
      <label>Backup recovery password (minimum 12 characters)</label>
      <input v-model="cb.recoveryPassword.value" type="password" minlength="12" autocomplete="new-password" placeholder="Create a strong recovery password" />
    </div>
    <div class="modal-actions">
      <span>{{ status.recovery_password_set ? 'Recovery password configured' : 'Recovery password not configured' }}</span>
      <button class="btn btn-secondary" @click="cb.saveRecoveryPassword">Save recovery password</button>
    </div>
  </div>

  <div class="quick-card">
    <div class="card-head">
      <div><h3>3. Automatic schedule</h3><p>Backups run while MyERP is open and the PC has internet access.</p></div>
    </div>
    <label class="form-field"><span>Enable automatic backups</span><input v-model="cb.scheduleEnabled.value" type="checkbox" /></label>
    <div class="form-field"><label>Repeat every (hours)</label><input v-model.number="cb.scheduleHours.value" type="number" min="1" max="720" /></div>
    <button class="btn btn-secondary" @click="cb.saveSchedule">Save schedule</button>
  </div>

  <div class="quick-card">
    <div class="card-head">
      <div><h3>4. Restore from Google Drive</h3><p>Enter the same recovery password used when the backup was created.</p></div>
    </div>
    <div class="form-field"><label>Recovery password</label><input v-model="cb.restorePassword.value" type="password" autocomplete="current-password" /></div>
    <div v-if="!backups.length" class="empty-state">No cloud backups found. Connect Google Drive and create your first backup.</div>
    <div v-for="file in backups" :key="file.id" class="table-footer">
      <div>
        <b>{{ file.name }}</b>
        <span>{{ new Date(file.createdTime).toLocaleString() }} · {{ file.size ? Math.round(Number(file.size) / 1024) + ' KB' : 'Size unavailable' }}</span>
      </div>
      <button class="btn btn-secondary btn-sm" :disabled="busy || !cb.restorePassword.value" @click="cb.restore(file)">Restore</button>
    </div>
  </div>

  <p class="table-footer">Backups are encrypted before upload. Google Drive cannot read their contents. Free Google storage is limited to the account's shared quota. Scheduled backups only run while MyERP is running.</p>
</template>
