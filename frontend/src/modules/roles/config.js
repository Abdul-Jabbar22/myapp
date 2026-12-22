// Roles & Permissions module definition.
export default {
  key: 'roles',
  title: 'Roles & Permissions',
  subtitle: 'Control access to ERP modules and actions',
  singular: 'Role',
  eyebrow: 'ADMINISTRATION',
  search: ['name', 'description'],
  fields: [
    ['name', 'Role name', 'text', true],
    ['description', 'Description', 'text'],
  ],
};
