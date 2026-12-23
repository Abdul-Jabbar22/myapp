import type { ModuleConfig } from '@/shared/types';

// Roles & Permissions module definition.
const config: ModuleConfig = {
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

export default config;
