// Suppliers module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'suppliers',
  title: 'Suppliers',
  subtitle: 'Manage vendors and supplier balances',
  singular: 'Supplier',
  search: ['code', 'name', 'phone'],
  fields: [
    ['code', 'Supplier code', 'text', true],
    ['name', 'Supplier name', 'text', true],
    ['phone', 'Phone', 'text'],
    ['email', 'Email', 'email'],
    ['address', 'Address', 'textarea'],
    ['opening_balance', 'Opening balance', 'number'],
  ],
};
