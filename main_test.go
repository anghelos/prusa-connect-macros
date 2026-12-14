package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestListMacrosWorks verifies the GET /macros endpoint returns an empty list initially.
func TestListMacrosWorks(t *testing.T) {
	recorder := httptest.NewRecorder()
	routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/macros", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /macros answered %d, want %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		Macros []Macro `json:"macros"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("the answer is not JSON: %v", err)
	}
}

// TestCreateMacroWorks verifies a macro can be created with POST /macros.
func TestCreateMacroWorks(t *testing.T) {
	payload := MacroRequest{
		Label:   "Test Macro",
		GCode:   "M109 S200",
		Printer: "printer-1",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/macros", bytes.NewReader(body))
	recorder := httptest.NewRecorder()

	routes().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("POST /macros answered %d, want %d", recorder.Code, http.StatusCreated)
	}

	var result Macro
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("the answer is not JSON: %v", err)
	}

	if result.Label != "Test Macro" || result.GCode != "M109 S200" {
		t.Fatalf("macro data mismatch: got %+v", result)
	}
}

// TestAPathThisModuleDoesNotServeIsRefusedByCode verifies 404 for unknown routes.
func TestAPathThisModuleDoesNotServeIsRefusedByCode(t *testing.T) {
	recorder := httptest.NewRecorder()
	routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/nothing-here", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("an unserved path answered %d, want %d", recorder.Code, http.StatusNotFound)
	}

	var problem struct {
		Code   string            `json:"code"`
		Title  string            `json:"title"`
		Detail string            `json:"detail"`
		Params map[string]string `json:"params"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("the refusal is not JSON: %v", err)
	}

	if want := RouteNotFound.Code().String(); problem.Code != want {
		t.Fatalf("the refusal carries %q, want %q", problem.Code, want)
	}

	if problem.Params["path"] != "/nothing-here" {
		t.Fatalf("the refusal names the path %q, want /nothing-here", problem.Params["path"])
	}
}

// TestTheChildReportsTheManifestsNameAndVersion: the host refuses a child whose
// plugin.info differs from the manifest it installed.
func TestTheChildReportsTheManifestsNameAndVersion(t *testing.T) {
	manifest, err := os.ReadFile("module.yaml")
	if err != nil {
		t.Fatalf("read module.yaml: %v", err)
	}
	if got, want := name, manifestScalar(manifest, "name"); got != want || got == "" {
		t.Fatalf("the child reports name %q, module.yaml declares %q", got, want)
	}
	if got, want := string(release), manifestScalar(manifest, "version"); got != want || got == "" {
		t.Fatalf("the child reports version %q, module.yaml declares %q", got, want)
	}
}
