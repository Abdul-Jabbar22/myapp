// Sidebar structure and permission-based filtering.
// Each item is [moduleKey, icon, label].
export type NavItem = [key: string, icon: string, label: string];
export interface NavSection {
  group: string;
  items: NavItem[];
}

export const nav: NavSection[] = [
  { group: 'OVERVIEW', items: [['dashboard', '▦', 'Dashboard']] },
  { group: 'SALES', items: [['sales', '▣', 'POS / Sales'], ['returns', '↩', 'Returns']] },
  { group: 'MASTERS', items: [['products', '▤', 'Products'], ['customers', '♙', 'Customers'], ['suppliers', '♧', 'Suppliers']] },
  { group: 'INVENTORY', items: [['purchase_orders', '▧', 'Purchase Orders'], ['grn', '⇩', 'Goods Receipt (GRN)']] },
  { group: 'ACCOUNTING', items: [['accounts', '◎', 'Chart of Accounts'], ['journals', '≡', 'Journal Entries'], ['vouchers', '⇄', 'Vouchers'], ['ledger', '☷', 'Accounts Ledger'], ['profit_loss', '↗', 'Profit & Loss'], ['balance_sheet', '▤', 'Balance Sheet']] },
  { group: 'ADMINISTRATION', items: [['users', '♙', 'Users'], ['roles', '♧', 'Roles & Permissions'], ['audit', '◷', 'Audit Log'], ['cloudbackup', '☁', 'Cloud Backup'], ['settings', '⚙', 'Profile & Settings']] },
];

// Modules that are covered by the "accounting" permissions instead of their own.
const ACCOUNTING_VIEWS = ['vouchers', 'ledger', 'profit_loss', 'balance_sheet'];

export function canSeeItem(key: string, permissions: string[]) {
  if (key === 'cloudbackup' || key === 'settings') return true;
  if (ACCOUNTING_VIEWS.includes(key)) return permissions.includes('payments.view') || permissions.includes('accounts.view');
  return permissions.includes(key + '.view') || permissions.includes(key + '.manage');
}

export function filterNav(sections: NavSection[], permissions: string[]) {
  return sections
    .map((section) => ({ ...section, items: section.items.filter((item) => canSeeItem(item[0], permissions)) }))
    .filter((section) => section.items.length);
}

// First module the user may open when they have no dashboard permission.
export function firstAccessibleKey(sections: NavSection[], permissions: string[]) {
  const item = sections.flatMap((s) => s.items).find(
    (i) => permissions.includes(i[0] + '.view') || permissions.includes(i[0] + '.manage'),
  );
  return item ? item[0] : null;
}
