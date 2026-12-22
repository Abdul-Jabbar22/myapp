// Journal Entries module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'journals',
  title: 'Journal Entries',
  subtitle: 'Record manual accounting journal headers',
  singular: 'Journal entry',
  search: ['entry_no', 'memo'],
  eyebrow: 'FINANCE',
  fields: [
    ['entry_no', 'Entry number', 'text', true],
    ['entry_date', 'Entry date', 'date', true],
    ['memo', 'Description', 'textarea'],
  ],
};
