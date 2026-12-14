# Prusa Connect Macros - Quick Start Guide

## What This Extension Does

The Prusa Connect Macros extension allows you to:
- **Create custom macro buttons** with user-friendly labels
- **Store G-code commands** for frequently used operations
- **Execute macros on-demand** with a single click
- **Organize macros by printer** for multi-printer setups

## Quick Setup

### Prerequisites
- Prusa Connect installed and running
- Go 1.26.11+
- Node 22.12+ with pnpm
- Git

### Build & Install

```bash
# Clone or navigate to the repository
cd prusa-connect-macros

# Fetch the Prusa Connect SDK (one-time)
make core

# Generate TypeScript client from API spec
make client

# Verify everything builds correctly
make check

# Create the release package
make release

# Install locally for testing
make install
```

## Using the Extension

### Configuration Page
1. Navigate to "Macros" in the Prusa Connect sidebar
2. Select a printer from the dropdown
3. Enter a button label (e.g., "Heat Nozzle to 200°C")
4. Enter the G-code command (e.g., `M109 S200`)
5. Click "Add Macro"

### Executing Macros
Once configured, macros appear in the macro list:
- Click **"Send"** to execute the macro on its assigned printer
- Click **"Delete"** to remove the macro

## API Endpoints

All endpoints are relative to `/api/v1/modules/com.github.aux.prusa3d.prusa-connect-macros`

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/macros` | List all configured macros |
| POST | `/macros` | Create a new macro |
| DELETE | `/macros/{id}` | Delete a macro |
| POST | `/macros/{id}/send` | Send macro's G-code to printer |

### Create Macro Example
```bash
curl -X POST http://localhost:8080/api/v1/modules/com.github.aux.prusa3d.prusa-connect-macros/macros \
  -H "Content-Type: application/json" \
  -d '{
    "label": "Heat Bed to 60°C",
    "gcode": "M140 S60",
    "printer": "printer-1"
  }'
```

## Common G-Code Examples

| Command | Purpose |
|---------|---------|
| `M109 S200` | Heat nozzle to 200°C and wait |
| `M140 S60` | Heat bed to 60°C |
| `M104 S0` | Turn off nozzle heater |
| `M140 S0` | Turn off bed heater |
| `G28` | Home all axes |
| `G29` | Auto bed leveling |
| `M600` | Filament change |
| `M301 P20 I0.1 D200` | PID autotune |

## Troubleshooting

### Module not appearing in sidebar
- Ensure the extension is installed: `prusa-connect module list`
- If not, run `make install` again
- Restart Prusa Connect

### Cannot create macros
- Check browser console for error messages (F12)
- Verify the printer dropdown has printers available
- Ensure all fields are filled in

### Macro doesn't send
- Verify the printer ID is correct
- Check Prusa Connect logs for G-code send errors
- Ensure the printer is online and accepting commands

## Development

### Project Structure
```
prusa-connect-macros/
├── main.go              # Backend API implementation
├── faults.go            # Error definitions
├── main_test.go         # Unit tests
├── openapi.json         # API specification
├── module.yaml          # Module manifest
├── ui/
│   └── src/
│       ├── index.ts     # Svelte entry point
│       ├── page.svelte  # Main UI component
│       ├── macros.ts    # API service layer
│       ├── host.ts      # Host context management
│       └── locales/
│           └── en.json  # English strings
└── Makefile             # Build automation
```

### Making Changes

1. **Backend changes** (Go):
   - Edit `main.go` or `faults.go`
   - Run `make check` to verify
   - Run `make release` to build

2. **API changes** (OpenAPI):
   - Edit `openapi.json`
   - Run `make client` to regenerate TypeScript client
   - Run `make check` to verify

3. **Frontend changes** (Svelte):
   - Edit `ui/src/page.svelte` or other UI files
   - Run `make ui-check` to lint and type-check
   - Changes appear live with `make install` + dev server

4. **Localization**:
   - Add new keys to `ui/src/locales/en.json`
   - Use `host.t('macros.key.name')` in components
   - To translate, copy `en.json` to `{lang}.json`

## Publishing

To publish to the Prusa Plugin Marketplace:

1. Update version in `module.yaml`
2. Add changelog entry to `CHANGELOG.md`
3. Create a GitHub release with tag `v{version}`
4. The CI workflow will build, sign, and submit to marketplace

See `README.md` for detailed publishing instructions.

## Support & Contributing

- Report issues on GitHub
- Pull requests are welcome
- Follow the existing code style and patterns
- Add tests for new functionality
