import type { ModuleConfig } from '@/shared/types';

// POS / Sales module definition. The page itself is a custom POS screen (see SalesView.vue).
const config: ModuleConfig = {
  key: 'sales',
  title: 'POS / Sales',
  subtitle: 'Create counter sales with customer-specific, editable selling rates',
  singular: 'Sales invoice',
  fields: [],
};

export default config;
