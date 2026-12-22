// Goods Receipt Notes module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'grn',
  title: 'Goods Receipt Notes',
  subtitle: 'Record goods received against purchase orders',
  singular: 'GRN',
  search: ['grn_no', 'po_no', 'supplier_name'],
  fields: [
    ['grn_no', 'GRN number', 'text', true],
    ['po_no', 'PO number', 'text'],
    ['supplier_name', 'Supplier', 'text'],
    ['received_date', 'Received date', 'date', true],
    ['total_qty', 'Total quantity', 'number'],
    ['notes', 'Notes', 'textarea'],
  ],
};
