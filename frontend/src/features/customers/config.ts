import type { ModuleConfig } from '@/shared/types';

// Customers module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'customers',
  title: 'Customers',
  subtitle: 'Manage customer accounts and contact information',
  singular: 'Customer',
  search: ['code', 'name', 'phone'],
  fields: [
    ['code', 'Customer code', 'text', true],
    ['name', 'Customer name', 'text', true],
    ['phone', 'Phone', 'text'],
    ['email', 'Email', 'email'],
    ['address', 'Address', 'textarea'],
    ['opening_balance', 'Opening balance', 'number'],
  ],
};

export default config;
