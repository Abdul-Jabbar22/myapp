// Users module definition.
export default {
  key: 'users',
  title: 'Users',
  subtitle: 'Manage staff accounts and their assigned roles',
  singular: 'User',
  eyebrow: 'ADMINISTRATION',
  deleteConfirm: 'Deactivate this user account?',
  search: ['name', 'email', 'role'],
  fields: [
    ['name', 'Full name', 'text', true],
    ['email', 'Email address', 'email', true],
    ['password', 'Password (10+ characters)', 'password'],
    ['role_id', 'Assigned role', 'select', 'roles'],
    ['is_active', 'Active status', 'select', ['Active', 'Inactive']],
  ],
};
