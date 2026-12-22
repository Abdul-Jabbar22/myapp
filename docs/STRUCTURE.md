# Frontend structure

```
src/
├── main.js                  app entry (unchanged)
├── App.vue                  shell only: auth gates, sidebar/topbar, active module view
├── core/                    pure helpers, no Vue state
│   ├── api.js               the ONLY file that imports the Wails bindings
│   ├── format.js            money, labels, display values
│   ├── pdf.js               jsPDF report builder
│   └── nav.js               sidebar groups + permission filtering
├── stores/                  shared state (singleton composables)
│   ├── useAuth.js  useNav.js  useTheme.js  useToast.js
├── composables/
│   ├── useCrud.js           list/search/modal/save/delete logic for table modules
│   └── useLocalBackup.js    local database backup (sidebar + dashboard)
├── components/              shared UI
│   ├── AppSidebar / AppTopbar / AppFooter   (unchanged props and events)
│   ├── CrudPage.vue  DataTable.vue  RecordModal.vue  PageHeading.vue
├── views/
│   ├── auth/                LoginView, SetupAdminView, ChangePasswordView, AuthCard
│   └── dashboard/           DashboardView, useDashboard
└── modules/                 one folder per module
    ├── registry.js          navigation key -> view
    ├── customers/ suppliers/ products/ returns/ purchase_orders/ grn/
    ├── purchases/ stock/ accounts/ journals/ vouchers/ audit/
    │       config.js + <Name>View.vue
    ├── sales/               POS: SalesView.vue, usePOS.js, config.js
    ├── users/ roles/        UsersView.vue / RolesView.vue (custom save logic)
    ├── reports/             ledger, profit & loss, balance sheet placeholder
    └── cloudbackup/         CloudBackupView.vue, useCloudBackup.js, config.js
```

## Add a new module
1. Create `modules/<name>/config.js` and `modules/<name>/<Name>View.vue` (copy `customers/`).
2. Register it in `modules/registry.js`.
3. Add it to the sidebar in `core/nav.js`.
4. If it needs a new backend call, add one line to `core/api.js`.

Dependency direction (keeps imports free of cycles): `modules / views -> components / composables / stores -> core`.
