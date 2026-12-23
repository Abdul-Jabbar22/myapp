import type { ModuleConfig } from '@/shared/types';

// Stock Movements module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'stock',
  title: 'Stock Movements',
  subtitle: 'Review stock receipts, issues and adjustments',
  singular: 'Stock movement',
  search: ['movement_type', 'reference'],
  eyebrow: 'OPERATIONS',
  fields: [
    ['product_id', 'Product ID', 'number', true],
    ['movement_date', 'Movement date', 'date', true],
    ['movement_type', 'Movement type', 'select', ['Opening', 'In', 'Out', 'Adjustment']],
    ['quantity', 'Quantity', 'number', true],
    ['reference', 'Reference', 'text'],
    ['notes', 'Notes', 'textarea'],
  ],
};

export default config;
