# PDF Reporting Update

- Replaced whole-application `window.print()` with data-driven PDF generation using `jspdf` and `jspdf-autotable`.
- Export opens the generated PDF in a separate window/tab using the operating system WebView/browser PDF viewer. That window contains only the report PDF, not the MyERP application shell.
- Dashboard exports the current dashboard KPIs. Module exports use the currently loaded and filtered records.
- A4 portrait is used by default; tables wider than six columns use landscape. Table headings repeat on each page; page numbers and a footer are added.
- Sensitive password/password_hash fields are excluded from exports.

## Build

Run `npm.cmd install` in `frontend` so npm resolves the added `jspdf` and `jspdf-autotable` dependencies and refreshes `package-lock.json`, then run `npm.cmd run build`. From the `myapp` root run `wails3 build`.

## Important scope

This exports the dashboard KPIs and data already available in the existing module list screens. It does not invent accounting statements (Trial Balance, Balance Sheet, Profit & Loss, tax, or full ledger reports); those require dedicated backend report queries and are separate work.
