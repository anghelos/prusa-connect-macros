# SDK Setup Guide - Prusa Connect Macros

## ✅ SDK is Now Installed!

The Prusa Connect SDK has been successfully downloaded and set up in this codespace. Here's what was done:

### Setup Summary

1. **Downloaded Prusa Connect Core** (v0.1.0-beta.1)
   - Located in: `.core/`
   - Contains: SDK, TypeScript packages, Svelte components

2. **Set up Go dependencies**
   - Go 1.27.3 is installed and ready
   - `github.com/prusa3d/prusa-connect/sdk` is available via local path replace in `go.mod`

3. **Built TypeScript/Svelte packages**
   - Svelte components: `.core/packages/svelte/dist/`
   - TypeScript SDK: `.core/packages/typescript/dist/`

4. **Fixed build issues**
   - Removed duplicate `refuse` function from main.go
   - Regenerated client SDK types from OpenAPI specification

### Build Commands

Here are the main commands you can use:

```bash
# Download SDK and build all components
make core

# Run all checks (Go vet, tests, client check, UI check)
make check

# Regenerate TypeScript client from openapi.json
make client

# Build just the UI
make ui-build

# Create a release package
make release

# Install locally for testing
make install

# Clean up generated files
make clean
```

### Project Structure

```
├── main.go                 # Backend server routes and handlers
├── faults.go              # Error definitions
├── module.yaml            # Extension metadata
├── openapi.json           # API specification
├── go.mod / go.sum        # Go dependencies
├── .core/                 # Prusa Connect SDK (auto-downloaded)
├── client/                # Generated TypeScript client
│   ├── src/
│   └── dist/
└── ui/                    # Configuration UI (Svelte)
    ├── src/
    └── dist/
```

### Current Status

**✅ Backend (Go):**
- `go vet` passes
- Tests pass
- Ready to build

**⚠️ Frontend (UI - needs attention):**
- Has TypeScript linting errors that need to be fixed
- These are mostly related to error handling and internationalization

### Next Steps

To complete the build:

1. **Fix UI TypeScript errors** - Address the linting errors in:
   - `ui/src/hello.ts` - Remove unused code or add proper typing
   - `ui/src/macros.ts` - Add proper error handling
   - `ui/src/page.svelte` - Fix promise handling and add translations

2. **Build the release:**
   ```bash
   make release
   ```

3. **Install locally (optional):**
   ```bash
   make install
   ```
   Then follow the printed instructions to run Prusa Connect locally.

### Environment Details

- **Go version:** 1.27.3
- **Node/pnpm:** Available (pnpm 12.16.1)
- **Git:** Available
- **SDK branch:** v0.1.0-beta.1

### Dependencies

All required dependencies are automatically managed by:
- `go mod` for Go packages
- `pnpm` for JavaScript packages  
- Makefile orchestration for the build pipeline

The SDK is used as a local replace in `go.mod`:
```go
replace github.com/prusa3d/prusa-connect/sdk => ./.core/sdk
```

This means the SDK is built into your local `.core/` directory and not fetched from a remote repository.

## Troubleshooting

**"Command not found" errors:**
- Ensure you're running commands in `/workspaces/prusa-connect-extension-example`
- Make sure `~/.local/bin` or similar is in your PATH for local tools

**SDK download fails:**
```bash
# Clear and retry
rm -rf .core
make core
```

**Stale dependencies:**
```bash
# Clean and rebuild
make clean
make check
```

**Port conflicts during install:**
- The default test server uses port 18480
- Change it in the Makefile's `install` target if needed

## Resources

- [Prusa Connect Repository](https://github.com/prusa3d/prusa-connect)
- Main Makefile with all build targets: [Makefile](./Makefile)
- Go backend code: [main.go](./main.go)
- UI code: [ui/](./ui/)
