// Shared types used across features.

/** A database row as returned by the Go backend. Values differ per table. */
export type Row = Record<string, any>;

export type FieldType = 'text' | 'email' | 'password' | 'number' | 'date' | 'select' | 'textarea' | 'search';

export interface SelectOption {
  value: string | number;
  label: string;
}

/** [key, label, input type, required (true) or select options / option source name] */
export type Field = [string, string, FieldType, (boolean | string | string[])?];

export interface ModuleConfig {
  key: string;
  title: string;
  subtitle?: string;
  singular?: string;
  eyebrow?: string;
  apiTable?: string;
  permissionModule?: string;
  deleteConfirm?: string;
  search?: string[];
  defaults?: Row;
  fields: Field[];
}

export interface AuthUser {
  id: number;
  name: string;
  email: string;
  role: string;
  permissions: string[];
  must_change_password: boolean;
}

export interface Receipt {
  title: string;
  number: string;
  date: string;
  info: [string, string][];
  head: string[];
  rows: (string | number)[][];
  total: string;
}
