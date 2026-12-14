# Prusa Connect Macros

A Prusa Connect extension that allows you to create custom G-code macro buttons for your printers. Configure button labels and G-code commands through the extension's settings page, and the buttons will appear on your printer's control page for quick access to frequently used commands.

## Features

- **Easy macro creation**: Add custom macros through a simple UI
- **Printer selection**: Choose which printer each macro applies to
- **Quick execution**: Click macro buttons to send G-code commands instantly
- **Macro management**: Edit and delete macros as needed

## Installation

This extension requires [Prusa Connect](https://github.com/prusa3d/prusa-connect).

```bash
make check     # Verify Go and UI code
make release   # Build the release
make install   # Install into Prusa Connect
```

## Development

Needs Go (the version in `go.mod`), Node 22.12+ and pnpm (`corepack enable`).

```bash
make check     # Go vet and tests, the client is current, the UI's lint, types and build
make release   # release/: module.yaml, ui/, one binary per platform in module.yaml
make install   # installs release/ into bin/try with Prusa Connect's own `module add`
```

## How it works

**Backend (Go)**:
- Manages macro storage and configuration
- Provides REST API endpoints for CRUD operations
- Handles G-code command sending (integration with printer API)

**Frontend (Svelte)**:
- Configuration page for creating and managing macros
- Printer selection dropdown
- Form for entering button labels and G-code commands
- List view of configured macros with send/delete actions

## API

The module exposes the following endpoints:

- `GET /macros` - List all configured macros
- `POST /macros` - Create a new macro
- `DELETE /macros/{id}` - Delete a macro
- `POST /macros/{id}/send` - Send a macro's G-code to its printer

## Architecture

```
┌─────────────────────┐
│   Prusa Connect     │
│      (Host)         │
└──────────┬──────────┘
           │
      ┌────┴────┐
      │          │
   ┌──▼──┐    ┌──▼──┐
   │  UI │    │ Go  │
   │     │    │     │
   └──┬──┘    └──┬──┘
      │          │
      └─────┬────┘
            │
      ┌─────▼──────┐
      │  Printers  │
      │  (Fleet)   │
      └────────────┘
```

## License

MIT - See LICENSE file for details

## Based on

[Prusa Connect Extension Template](https://github.com/prusa3d/prusa-connect-extension-example)
