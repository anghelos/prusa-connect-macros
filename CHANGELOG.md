# Changelog

What an operator sees change when they upgrade this module, newest release
first. `version:` in `module.yaml` is the newest heading below.

Write the entry in the same change as the code. One bullet per behaviour a
person outside this repository can observe: a route, a setting, a screen, a
refusal. Name the route and the setting key, never a function or a file.

## 1.0.0 - 2026-12-14

### Added

- `GET /macros` lists all configured macros.
- `POST /macros` creates a new macro with label, G-code, and printer.
- `DELETE /macros/{id}` removes a macro.
- `POST /macros/{id}/send` sends a macro's G-code to its printer.
- Macros: a configuration page showing all printers and allowing users to create, view, and delete macros.
- Macro execution: buttons to send G-code commands to printers on demand.
- Printer selection: choose which printer each macro applies to during creation.
