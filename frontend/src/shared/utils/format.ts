// Shared formatting helpers used by tables, reports and the POS screen.

// Keys whose values are shown as currency in tables and PDF reports.
export const MONEY_KEYS = ['total', 'paid', 'amount', 'sale_price', 'purchase_price', 'opening_balance'];

// Keys that are never shown in tables or exported to PDF reports.
export const HIDDEN_KEYS = ['created_at'];
export const SENSITIVE_KEYS = ['password', 'password_hash'];

export const money = (v: unknown): string =>
  new Intl.NumberFormat('en-PK', { style: 'currency', currency: 'PKR', maximumFractionDigits: 0 }).format(Number(v || 0));

export const fmt = (v: unknown) => (v === null || v === undefined || v === '' ? '—' : v);

export function label(key: string): string {
  return key.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}

// Display value for a table cell.
export function displayValue(key: string, val: unknown) {
  if (MONEY_KEYS.includes(key)) return money(val);
  if (key === 'is_active') return val ? 'Active' : 'Inactive';
  return fmt(val);
}

// Plain-text value for a PDF cell (same rules, but empty values stay as a dash).
export function pdfValue(key: string, val: unknown): string {
  if (MONEY_KEYS.includes(key) && val !== null && val !== undefined && val !== '') return money(val);
  if (key === 'is_active') return val ? 'Active' : 'Inactive';
  return val === null || val === undefined || val === '' ? '—' : String(val);
}

// Column keys of a list, in the order of the first row.
export function visibleKeys(rows: Record<string, unknown>[], extraHidden: string[] = []): string[] {
  if (!rows.length) return [];
  return Object.keys(rows[0]).filter((k) => !HIDDEN_KEYS.includes(k) && !extraHidden.includes(k));
}
