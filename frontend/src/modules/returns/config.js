// Sales & Purchase Returns module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'returns',
  title: 'Sales & Purchase Returns',
  subtitle: 'Record customer returns and supplier returns',
  singular: 'Return',
  search: ['return_no', 'return_type', 'party_name'],
  fields: [
    ['return_no', 'Return number', 'text', true],
    ['return_type', 'Return type', 'select', ['Sales Return', 'Purchase Return']],
    ['party_name', 'Customer / Supplier', 'text', true],
    ['return_date', 'Return date', 'date', true],
    ['reference_no', 'Original invoice / bill', 'text'],
    ['amount', 'Return amount', 'number', true],
    ['reason', 'Reason', 'textarea'],
  ],
};
