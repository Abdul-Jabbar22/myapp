import type { ModuleConfig } from '@/shared/types';

// Chart of Accounts module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'accounts',
  title: 'Chart of Accounts',
  subtitle: 'Maintain the accounts used for financial reporting',
  singular: 'Account',
  search: ['code', 'name', 'type'],
  eyebrow: 'FINANCE',
  fields: [
    ['code', 'Account code', 'text', true],
    ['name', 'Account name', 'text', true],
    ['type', 'Account type', 'select', ['Asset', 'Liability', 'Equity', 'Income', 'Expense']],
    ['opening_balance', 'Opening balance', 'number'],
  ],
};

export default config;
