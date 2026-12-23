import type { Component } from 'vue';
import SettingsView from '@/features/settings/SettingsView.vue';
import AccountingView from '@/features/accounting/AccountingView.vue';
// Maps a navigation key to the view that renders it.
// To add a module: create features/<name>/ (config + view), register it here and add it to app/navigation.ts.
import DashboardView from '@/features/dashboard/DashboardView.vue';

import CustomersView from '@/features/customers/CustomersView.vue';
import SuppliersView from '@/features/suppliers/SuppliersView.vue';
import ProductsView from '@/features/products/ProductsView.vue';
import SalesView from '@/features/sales/SalesView.vue';
import PurchaseOrdersView from '@/features/purchase-orders/PurchaseOrdersView.vue';
import PurchasesView from '@/features/purchases/PurchasesView.vue';
import StockView from '@/features/stock/StockView.vue';
import AccountsView from '@/features/accounts/AccountsView.vue';
import VouchersView from '@/features/vouchers/VouchersView.vue';
import UsersView from '@/features/users/UsersView.vue';
import RolesView from '@/features/roles/RolesView.vue';
import AuditView from '@/features/audit/AuditView.vue';
import CloudBackupView from '@/features/cloudbackup/CloudBackupView.vue';

import customersConfig from '@/features/customers/config';
import suppliersConfig from '@/features/suppliers/config';
import productsConfig from '@/features/products/config';
import salesConfig from '@/features/sales/config';
import purchaseOrdersConfig from '@/features/purchase-orders/config';
import purchasesConfig from '@/features/purchases/config';
import stockConfig from '@/features/stock/config';
import accountsConfig from '@/features/accounts/config';
import usersConfig from '@/features/users/config';
import rolesConfig from '@/features/roles/config';
import auditConfig from '@/features/audit/config';
import cloudBackupConfig from '@/features/cloudbackup/config';

// view: component to render, config: module definition (used for the page title), props: extra props for the view.
export interface RegistryEntry {
  view: Component;
  config: { title: string };
  props?: Record<string, unknown>;
}

export const registry: Record<string, RegistryEntry> = {
  settings: { view: SettingsView, config: { title: 'Profile & Settings' } },
  dashboard: { view: DashboardView, config: { title: 'Dashboard' } },
  customers: { view: CustomersView, config: customersConfig },
  suppliers: { view: SuppliersView, config: suppliersConfig },
  products: { view: ProductsView, config: productsConfig },
  sales: { view: SalesView, config: salesConfig },
  purchase_orders: { view: PurchaseOrdersView, config: purchaseOrdersConfig },
  purchases: { view: PurchasesView, config: purchasesConfig },
  stock: { view: StockView, config: stockConfig },
  accounts: { view: AccountsView, config: accountsConfig },
  users: { view: UsersView, config: usersConfig },
  roles: { view: RolesView, config: rolesConfig },
  audit: { view: AuditView, config: auditConfig },
  cloudbackup: { view: CloudBackupView, config: cloudBackupConfig },
  grn: { view: AccountingView, config: { title: 'Goods Receipt (GRN)' }, props: { mode: 'grn' } },
  returns: { view: AccountingView, config: { title: 'Sales Returns' }, props: { mode: 'returns' } },
  journals: { view: AccountingView, config: { title: 'Journal Entries' }, props: { mode: 'journals' } },
  vouchers: { view: VouchersView, config: { title: 'Vouchers' } },
  ledger: { view: AccountingView, config: { title: 'Accounts Ledger' }, props: { mode: 'ledger' } },
  profit_loss: { view: AccountingView, config: { title: 'Profit & Loss' }, props: { mode: 'profit_loss' } },
  balance_sheet: { view: AccountingView, config: { title: 'Balance Sheet' }, props: { mode: 'balance_sheet' } },
};
