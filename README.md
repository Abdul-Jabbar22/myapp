# MyERP Desktop

A local-first desktop ERP foundation built with **Wails v3 + Go + Vue 3 + SQLite**. Go owns database access and business rules; Vue provides the desktop UI; SQLite stores data on the local PC. Payroll is intentionally not included.

## Included basic ERP modules

- Dashboard and local database backup.
- Customers and suppliers, each automatically linked to an individual ledger account in the Chart of Accounts.
- Products, warehouses, sales invoice register, purchase invoice register, payments/receipts and stock movements.
- Chart of Accounts with parent/child control accounts and manual journal-entry headers.
- First-run administrator provisioning (no shipped/default credentials), password hashing, sign-in/sign-out and password change.
- User management, role management and module/action permissions (`view`, `create`, `edit`, `delete`; user and role administration use `manage`).
- Server-side permission checks in Go service methods, not just hidden frontend navigation.
- Basic audit log for record, user, role and password changes.
- Fresh SQLite schema initialization for this release and basic protections for system and party ledger accounts.

## First launch and administrator setup

On a fresh database, the application displays a first-run setup screen. Create the administrator using the customer's own name, email and password (minimum 10 characters). No default administrator username or password is shipped. The first administrator receives the Super Admin role. After setup, sign in with the credentials you created and add staff accounts from **Administration → Users**.

## Automatic customer and supplier ledgers

When a customer is saved, the system creates a linked child ledger account under **1100 – Accounts Receivable** (code pattern `1100-000001`). When a supplier is saved, it creates a linked child ledger account under **2100 – Accounts Payable** (code pattern `2100-000001`). The party record stores the linked account ID, and editing the party name or opening balance updates its ledger account. These linked/system accounts are protected from manual deletion or editing.

## Appearance themes

The application includes a theme switch in the top-right header. It cycles through **Light → Dark → System**. The selected preference is saved locally in the WebView and restored on the next launch.

## Requirements

Install on Windows:

1. Go 1.26 or newer (the `go.mod` file declares Go 1.26.0).
2. Node.js LTS and npm.
3. Wails v3 CLI compatible with the project's Wails v3.0.0 dependency.
4. Microsoft Edge WebView2 Runtime.

Check versions:

```bash
go version
node --version
npm --version
wails3 version
```

## Run in development

Run from the folder containing `go.mod` and `Taskfile.yml`:

```bash
cd frontend
npm install
cd ..
go mod tidy
wails3 dev -config ./build/config.yml -port 9245
```

Wails generates TypeScript bindings from the Go service during startup. The frontend imports the generated `ERPService` namespace from `frontend/bindings/myerp/internal/erp/index.ts`. Do not manually edit generated bindings. The binding path follows the Go module name (`myerp`) and package folder.

## Production build

Use the build task defined by the project:

```bash
wails3 task build
```

## Local data

- Fresh-release Windows database: `%AppData%\MyERP\myerp-fresh.db` (the application uses the operating-system config directory).
- Existing `%AppData%\MyERP\erp.db` files are left untouched; this release starts with a separate empty database and asks you to create the first administrator.
- Backups: `%AppData%\MyERP\Backups\erp-backup-YYYYMMDD-HHMMSS.db`

The dashboard displays the active database path. Close MyERP before manually opening or modifying the SQLite file with DB Browser for SQLite.

## Scope and limitations

This is a basic ERP foundation, not a fully audited or certified accounting package. Sales and purchase registers currently store invoice headers; invoice line items, automated stock valuation, complete double-entry posting, bank reconciliation, tax filing, financial statements, multi-company/branch workflows and backup restore still need implementation and testing before live financial use. The application is local single-PC software; user accounts and permissions control access within that desktop application, not remote multi-device access.

Payroll is excluded by design.

## Wails binding / sign-in troubleshooting

The frontend imports the generated service module directly from
`frontend/bindings/myerp/internal/erp/erpservice.ts`. The sign-in handler first uses the
normal generated `ERPService.Login` binding and falls back to Wails v3's
name-based bridge (`myerp/internal/erp.ERPService.Login`) if an older/incomplete generated
binding module does not expose `Login`.

If you update Go service methods, regenerate bindings from the project root:

```bash
wails3 generate bindings -ts
wails3 dev -config ./build/config.yml -port 9245
```

Do not manually edit files under `frontend/bindings`; Wails recreates them.
