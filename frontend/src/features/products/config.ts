import type { ModuleConfig } from '@/shared/types';

// Products & Services module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
const config: ModuleConfig = {
  key: 'products',
  title: 'Products & Services',
  subtitle: 'Maintain your product catalogue, prices and stock levels',
  singular: 'Product',
  search: ['sku', 'name', 'category'],
  defaults: { unit: 'pcs' },
  fields: [
    ['sku', 'SKU / Code', 'text', true],
    ['name', 'Product name', 'text', true],
    ['category', 'Category', 'text'],
    ['unit', 'Unit', 'text'],
    ['purchase_price', 'Purchase price', 'number'],
    ['sale_price', 'Sale price', 'number'],
    ['stock_qty', 'Opening stock', 'number'],
    ['reorder_level', 'Reorder level', 'number'],
  ],
};

export default config;
