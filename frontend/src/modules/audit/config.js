// Audit Log module definition: labels, search keys and form fields.
// Field format: [key, label, input type, required (true) or select options].
export default {
  key: 'audit',
  title: 'Audit Log',
  subtitle: 'Review user activity and changes made in the ERP',
  singular: 'Audit entry',
  search: ['action', 'module', 'details', 'user_name'],
  eyebrow: 'ADMINISTRATION',
  fields: [],
};
