import type { ModuleConfig } from '@/shared/types';

// Purchase Orders module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'purchase_orders',
  title: 'Purchase Orders',
  subtitle: 'Create and track supplier purchase orders',
  singular: 'Purchase order',
  search: ['po_no', 'supplier_name', 'status'],
  defaults: { status: 'Draft' },
  fields: [
    ['po_no', 'PO number', 'text', true],
    ['supplier_name', 'Supplier', 'text', true],
    ['order_date', 'Order date', 'date', true],
    ['expected_date', 'Expected delivery', 'date'],
    ['total', 'Order total', 'number'],
    ['status', 'Status', 'select', ['Draft', 'Approved', 'Partially Received', 'Received', 'Cancelled']],
    ['notes', 'Notes', 'textarea'],
  ],
};

export default config;
