# MyERP Reporting & UI Update

This update is based on the existing combined MyERP project and preserves its Wails v3 + Go + Vue 3 + SQLite structure.

## Included in this update
- Added Export PDF controls to the Dashboard and every existing record-list module.
- PDF output uses the browser's print dialog; choose **Save as PDF** as the destination. The report includes the current module title, generation timestamp, active search filter, and the currently loaded/filtered records.
- Added print-specific A4 landscape styling, repeated table headers, clean report typography, and removal of navigation/action controls from printed output.
- Switched the UI font stack to Inter and uses the bundled `frontend/public/Inter-Medium.ttf` font.

## Important scope note
The current backend exposes record-list and dashboard summary APIs, not a complete reporting API for every financial statement. Therefore this update exports the data currently loaded by each existing screen; it does not yet create new ledger-based Trial Balance, Balance Sheet, Profit & Loss, tax, or ageing report queries. Those require additional backend accounting/reporting queries and reconciliation tests.

## Build on Windows
From `myapp`:
```powershell
cd frontend
npm.cmd install
npm.cmd run build
cd ..
wails3 build
```
For a Windows installer, ensure NSIS is on PATH and run:
```powershell
$env:Path += ";C:\Program Files (x86)\NSIS"
wails3 package
```
