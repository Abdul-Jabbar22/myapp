// Vouchers module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'vouchers',
  title: 'Vouchers',
  subtitle: 'Manage payment and receipt vouchers',
  singular: 'Voucher',
  search: ['payment_no', 'party_type', 'direction'],
  eyebrow: 'FINANCE',
  // Vouchers are stored in the backend 'payments' table and use the payments permissions.
  apiTable: 'payments',
  permissionModule: 'payments',
  fields: [
    ['payment_no', 'Voucher number', 'text', true],
    ['payment_date', 'Voucher date', 'date', true],
    ['party_type', 'Party type', 'select', ['Customer', 'Supplier', 'Other']],
    ['party_id', 'Party ID', 'number'],
    ['direction', 'Voucher type', 'select', ['Receipt', 'Payment']],
    ['amount', 'Amount', 'number', true],
    ['method', 'Payment method', 'select', ['Cash', 'Bank Transfer', 'Card', 'Cheque']],
    ['reference', 'Reference', 'text'],
    ['notes', 'Notes', 'textarea'],
  ],
};
