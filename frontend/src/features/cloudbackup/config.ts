import type { ModuleConfig } from '@/shared/types';

// Cloud Backup module definition (custom page, no generic table).
const config: ModuleConfig = {
  key: 'cloudbackup',
  title: 'Cloud Backup',
  subtitle: 'Encrypted backups in your own Google Drive account.',
  fields: [],
};

export default config;
