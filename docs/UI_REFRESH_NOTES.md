# MyERP UI Refresh

## Changes
- Replaced the long flat sidebar with compact collapsible navigation groups.
- Added an expand/collapse sidebar control and persisted its preference locally.
- Made the light theme use a light sidebar and the dark theme use a dark sidebar.
- Kept the existing Light / Dark / System theme cycle and persisted theme selection.
- Reduced sidebar width, page padding, dashboard card spacing and table spacing.
- Removed the fixed 1600px content cap so the workspace uses available desktop width.
- Added responsive layouts for narrower windows.
- Preserved existing module keys, permission filtering, Wails service calls and CRUD handlers.

## Build
From the project root:

```powershell
cd frontend
npm.cmd ci
npm.cmd run build
cd ..
wails3 build
```

The production build runs the frontend build and embeds `frontend/dist` into the Wails application.

## Notes
The project source was updated, but a production build could not be verified in the preparation environment because `npm ci` timed out while retrieving dependencies. Run the build commands above on the Windows development machine before distributing the installer.
