# Project structure

    main.go                 Wails entry point
    internal/erp/           Go business logic and database
    internal/platform/      OS-specific code
    frontend/src/
      app/                  startup, shell, navigation, module registry, global styles
      features/<name>/      everything belonging to one module (views, composables, config)
      shared/api/           the only place that calls the Go backend
      shared/components/    reusable UI
      shared/composables/   reusable logic (CRUD, theme, toast, profile)
      shared/types/         shared TypeScript types
      shared/utils/         formatting and PDF

Import aliases: `@/` is `frontend/src`, `@bindings/` is `frontend/bindings`.

Bindings are generated as TypeScript (`wails3 generate bindings -ts`, set in `build/Taskfile.yml`).
Type check with `npm run typecheck` inside `frontend`.
