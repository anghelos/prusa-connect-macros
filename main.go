// Command macros is a module with both halves: this process, which serves
// routes to manage and send G-code macros, and a browser bundle under ui/,
// which provides a configuration page and control buttons.
//
// # The routes
//
//	GET /macros                   list all configured macros
//	POST /macros                  add a new macro
//	DELETE /macros/:id            delete a macro
//	POST /macros/:id/send         send the macro's G-code to the printer
//
// The paths are relative to the mount, so a caller reaches them at
// /api/v1/modules/com.github.aux.prusa3d.prusa-connect-macros/*. The host
// decides who may call it and then makes the call.
//
// # Installing it
//
//	sh install.sh
//
// README.md says what that runs and why every change is a new install.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"

	"github.com/prusa3d/prusa-connect/sdk/extension"
	"github.com/prusa3d/prusa-connect/sdk/fault"
	"github.com/prusa3d/prusa-connect/sdk/routesapi"
	"github.com/prusa3d/prusa-connect/sdk/wire"
	"github.com/prusa3d/prusa-connect/sdk/wirerpc"
)

// manifestYAML is module.yaml, built into the binary. The host asks the child
// what it is and refuses one whose name or version differs from the manifest
// it installed (RESOURCE_MANIFEST_DISAGREES), so both are read from the
// manifest itself rather than written a second time here: raising `version`
// in module.yaml is the whole of a release.
//
//go:embed module.yaml
var manifestYAML []byte

// What this child reports when the host asks it what it is.
//
//nolint:gochecknoglobals // read once from the embedded manifest.
var (
	name    = manifestScalar(manifestYAML, "name")
	release = extension.Version(manifestScalar(manifestYAML, "version"))
)

// manifestScalar is the value of a top-level `key: value` line of the
// manifest, without a trailing comment or quotes. It is enough for the two
// scalars above; the host reads the whole manifest with a YAML parser.
func manifestScalar(document []byte, key string) string {
	for _, line := range strings.Split(string(document), "\n") {
		value, found := strings.CutPrefix(line, key+":")
		if !found {
			continue
		}
		if comment := strings.Index(value, " #"); comment >= 0 {
			value = value[:comment]
		}

		return strings.Trim(strings.TrimSpace(value), `"'`)
	}

	return ""
}

// Macro represents a single G-code macro.
type Macro struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	GCode   string `json:"gcode"`
	Printer string `json:"printer"`
}

// MacroRequest is the payload for creating a macro.
type MacroRequest struct {
	Label   string `json:"label"`
	GCode   string `json:"gcode"`
	Printer string `json:"printer"`
}

// SendRequest is the payload for sending a macro to a printer.
type SendRequest struct {
	PrinterID string `json:"printer_id"`
	GCode     string `json:"gcode"`
}

// Settings holds the configuration for this module.
type Settings struct {
	Macros map[string]Macro `json:"macros"`
}

// held is the settings this module is running on. It is an atomic value because
// plugin.configure is answered on the wire goroutine and the routes are served
// on others.
//
//nolint:gochecknoglobals // the one piece of state this skeleton has.
var held atomic.Pointer[Settings]

// settings is what this module is running on.
func settings() Settings {
	if current := held.Load(); current != nil {
		return *current
	}

	return Settings{Macros: make(map[string]Macro)}
}

// openAPI is the fragment describing the routes, with every path relative to
// the mount.
//
//go:embed openapi.json
var openAPI []byte

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(1)
	}
}

// run writes the handshake line and then serves frames until the host closes
// the channel.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	line, err := wire.Handshake{
		Protocol: wire.ProtocolMajor,
		MinMinor: wire.MinMinor,
		MaxMinor: wire.MaxMinor,
		Address:  wire.StdioAddress,
	}.Line()
	if err != nil {
		return fmt.Errorf("render the handshake: %w", err)
	}

	if _, err = os.Stdout.WriteString(line); err != nil {
		return fmt.Errorf("write the handshake: %w", err)
	}

	conn, err := wirerpc.NewConn(stdio{}, wirerpc.Options{
		Role:    wirerpc.RoleChild,
		Methods: methods(),
	})
	if err != nil {
		return fmt.Errorf("build the session: %w", err)
	}

	fmt.Fprintf(os.Stderr, "%s %s is serving on stdio as pid %d\n", name, release, os.Getpid())

	if err = conn.Serve(ctx); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

// methods is the lifecycle set every child answers, plus the calls that
// carry this module's own HTTP surface.
func methods() wirerpc.Methods {
	return wirerpc.Methods{
		wirerpc.MethodInfo: func(context.Context, wirerpc.Call) (any, error) {
			return routesapi.Describe(
				wirerpc.Info{
					Name:     name,
					Version:  release,
					Contract: wirerpc.Contract,
					Serves:   []wirerpc.Method{wirerpc.MethodConfigure},
				}, openAPI)
		},
		wirerpc.MethodConfigure: wirerpc.Configure(func(_ context.Context, sent Settings) error {
			if sent.Macros == nil {
				sent.Macros = make(map[string]Macro)
			}

			held.Store(&sent)

			return nil
		}),
		wirerpc.MethodShutdown: func(context.Context, wirerpc.Call) (any, error) {
			fmt.Fprintf(os.Stderr, "%s was asked to stop\n", name)

			return nil, nil
		},
		routesapi.MethodServe: routesapi.Serve(routes()),
	}
}

// routes is the surface this module serves.
func routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /macros", func(w http.ResponseWriter, r *http.Request) {
		s := settings()
		macros := make([]Macro, 0, len(s.Macros))
		for _, macro := range s.Macros {
			macros = append(macros, macro)
		}

		answer(w, http.StatusOK, map[string]any{
			"macros": macros,
		})
	})

	mux.HandleFunc("POST /macros", func(w http.ResponseWriter, r *http.Request) {
		var req MacroRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			refuse(w, r, InvalidRequest.
				New("failed to parse request body").
				With(fault.StringParam("error", err.Error())))
			return
		}

		if req.Label == "" {
			refuse(w, r, InvalidRequest.
				New("label is required").
				With(fault.StringParam("field", "label")))
			return
		}

		if req.GCode == "" {
			refuse(w, r, InvalidRequest.
				New("gcode is required").
				With(fault.StringParam("field", "gcode")))
			return
		}

		if req.Printer == "" {
			refuse(w, r, InvalidRequest.
				New("printer is required").
				With(fault.StringParam("field", "printer")))
			return
		}

		s := settings()
		id := fmt.Sprintf("macro_%d", len(s.Macros)+1)

		macro := Macro{
			ID:      id,
			Label:   req.Label,
			GCode:   req.GCode,
			Printer: req.Printer,
		}

		s.Macros[id] = macro
		held.Store(&s)

		answer(w, http.StatusCreated, macro)
	})

	mux.HandleFunc("DELETE /macros/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		s := settings()
		if _, exists := s.Macros[id]; !exists {
			refuse(w, r, NotFound.
				New("macro not found").
				With(fault.StringParam("id", id)))
			return
		}

		delete(s.Macros, id)
		held.Store(&s)

		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /macros/{id}/send", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		s := settings()
		macro, exists := s.Macros[id]
		if !exists {
			refuse(w, r, NotFound.
				New("macro not found").
				With(fault.StringParam("id", id)))
			return
		}

		// In a real implementation, we would use the routesapi to send
		// the G-code command to the printer. For now, we just acknowledge.
		answer(w, http.StatusOK, map[string]any{
			"status":  "sent",
			"macro":   macro.ID,
			"printer": macro.Printer,
			"gcode":   macro.GCode,
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		refuse(w, r, RouteNotFound.
			New("this module serves no route at "+r.URL.Path).
			With(fault.StringParam("path", r.URL.Path)))
	})

	return mux
}

// answer writes one JSON body.
func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(body)
}

// refuse answers a request with an error.
func refuse(w http.ResponseWriter, r *http.Request, f *fault.Fault) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(f.StatusCode)

	_ = json.NewEncoder(w).Encode(f.Message)
}

// stdio is the pair the host handed over. Close shuts the reading half, which
// is what ends a session whose host has gone quiet.
type stdio struct{}

func (stdio) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (stdio) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (stdio) Close() error                { return os.Stdin.Close() }
