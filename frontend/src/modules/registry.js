import SettingsView from './settings/SettingsView.vue';
import AccountingView from './accounting/AccountingView.vue';
// Maps a navigation key to the view that renders it.
// To add a module: create modules/<name>/ (config + view), register it here and add it to core/nav.js.
import DashboardView from '../views/dashboard/DashboardView.vue';

import CustomersView from './customers/CustomersView.vue';
import SuppliersView from './suppliers/SuppliersView.vue';
import ProductsView from './products/ProductsView.vue';
import SalesView from './sales/SalesView.vue';
import ReturnsView from './returns/ReturnsView.vue';
import PurchaseOrdersView from './purchase_orders/PurchaseOrdersView.vue';
import GrnView from './grn/GrnView.vue';
import PurchasesView from './purchases/PurchasesView.vue';
import StockView from './stock/StockView.vue';
import AccountsView from './accounts/AccountsView.vue';
import JournalsView from './journals/JournalsView.vue';
import VouchersView from './vouchers/VouchersView.vue';
import ReportDeferredView from './reports/ReportDeferredView.vue';
import { ledgerConfig, profitLossConfig, balanceSheetConfig } from './reports/config';
import UsersView from './users/UsersView.vue';
import RolesView from './roles/RolesView.vue';
import AuditView from './audit/AuditView.vue';
import CloudBackupView from './cloudbackup/CloudBackupView.vue';

import customersConfig from './customers/config';
import suppliersConfig from './suppliers/config';
import productsConfig from './products/config';
import salesConfig from './sales/config';
import returnsConfig from './returns/config';
import purchaseOrdersConfig from './purchase_orders/config';
import grnConfig from './grn/config';
import purchasesConfig from './purchases/config';
import stockConfig from './stock/config';
import accountsConfig from './accounts/config';
import journalsConfig from './journals/config';
import vouchersConfig from './vouchers/config';
import usersConfig from './users/config';
import rolesConfig from './roles/config';
import auditConfig from './audit/config';
import cloudBackupConfig from './cloudbackup/config';

// view: component to render, config: module definition (used for the page title), props: extra props for the view.
export const registry = {
  settings: { view: SettingsView, config: { title: 'Profile & Settings' } },
  dashboard: { view: DashboardView, config: { title: 'Dashboard' } },
  customers: { view: CustomersView, config: customersConfig },
  suppliers: { view: SuppliersView, config: suppliersConfig },
  products: { view: ProductsView, config: productsConfig },
  sales: { view: SalesView, config: salesConfig },
  returns: { view: ReturnsView, config: returnsConfig },
  purchase_orders: { view: PurchaseOrdersView, config: purchaseOrdersConfig },
  grn: { view: GrnView, config: grnConfig },
  purchases: { view: PurchasesView, config: purchasesConfig },
  stock: { view: StockView, config: stockConfig },
  accounts: { view: AccountsView, config: accountsConfig },
  journals: { view: JournalsView, config: journalsConfig },
  ledger: { view: ReportDeferredView, config: ledgerConfig, props: { config: ledgerConfig } },
  profit_loss: { view: ReportDeferredView, config: profitLossConfig, props: { config: profitLossConfig } },
  balance_sheet: { view: ReportDeferredView, config: balanceSheetConfig, props: { config: balanceSheetConfig } },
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
