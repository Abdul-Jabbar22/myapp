import type { ModuleConfig } from '@/shared/types';

// Purchase Invoices module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'purchases',
  title: 'Purchase Invoices',
  subtitle: 'Record supplier bills and monitor payables',
  singular: 'Purchase invoice',
  search: ['invoice_no', 'status'],
  eyebrow: 'OPERATIONS',
  defaults: { status: 'Unpaid' },
  fields: [
    ['invoice_no', 'Bill number', 'text', true],
    ['supplier_id', 'Supplier ID', 'number'],
    ['invoice_date', 'Bill date', 'date', true],
    ['due_date', 'Due date', 'date'],
    ['subtotal', 'Subtotal', 'number'],
    ['tax', 'Tax', 'number'],
    ['total', 'Total', 'number', true],
    ['paid', 'Paid amount', 'number'],
    ['status', 'Status', 'select', ['Unpaid', 'Partially Paid', 'Paid', 'Overdue']],
    ['notes', 'Notes', 'textarea'],
  ],
};

export default config;
