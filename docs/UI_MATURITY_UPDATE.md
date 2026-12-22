# MyERP UI maturity update

## What changed
- Extracted the application navigation into `src/components/AppSidebar.vue`.
- Extracted the workspace header into `src/components/AppTopbar.vue`.
- Added `src/components/AppFooter.vue` as a consistent workspace footer.
- Sidebar now occupies the viewport height; only its navigation list scrolls. Brand/workspace identity and database/profile actions remain anchored.
- Main workspace uses a flex layout so the footer stays at the bottom on short pages and follows content on long pages.
- Preserved existing route navigation, permission-filtered menu items, collapse state, theme switch, backup and sign-out handlers.
- Added thin themed scrollbars and dark/light footer styling.

## Build on Windows
```powershell
cd myapp\frontend
npm.cmd install
npm.cmd run build
cd ..
wails3 build
```

`npm.cmd install` is recommended because the project dependencies include the PDF packages from the previous update and the lockfile may need refreshing. The UI changes were source-reviewed, but a production build requires dependency installation in the user's Windows environment.


## December 18 — module structure and POS update
- Removed Warehouses from the visible navigation and removed the warehouse CRUD route from the backend module allowlist. Existing legacy warehouse rows are not dropped from client databases.
- Navigation now groups POS/Sales, Returns, Products, Customers, Suppliers, Inventory (Purchase Orders and GRN), Accounting (Chart of Accounts, Journal Entries, Vouchers, Accounts Ledger, Profit & Loss, Balance Sheet), and Administration.
- Added SQLite tables and CRUD support for Purchase Orders, GRNs and Returns.
- Added a dedicated POS screen with walk-in/customer selection, product selection, quantity, editable per-item unit rate, per-line discount, received amount, invoice summary and sale posting. Posting writes sales invoice and item lines, reduces product stock and records stock movements in one database transaction.
- Added A− / A+ zoom controls (80%–120%) with local persistence.
- Advanced Accounts Ledger, Profit & Loss and Balance Sheet screens are placeholders by design. Their accounting calculations/reporting are explicitly deferred; no dummy figures are shown.
- Important scope note: Purchase Order and GRN currently provide document-level entry/registers. Item-level PO/GRN receiving workflow and automatic stock posting from GRN remain future work. POS sales line details are stored in `sales_lines`; a dedicated invoice detail/drill-down screen is not included yet.
