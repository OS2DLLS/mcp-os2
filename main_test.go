package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func call(t *testing.T, s *server, method string, params any) rpcResponse {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	resp := s.handle(rpcRequest{JSONRPC: "2.0", ID: 1, Method: method, Params: raw})
	if resp == nil {
		t.Fatalf("method %s returned no response", method)
	}
	return *resp
}

func TestInitializeAndCapabilities(t *testing.T) {
	s := newServer()
	resp := call(t, s, "initialize", map[string]any{"protocolVersion": protocolVersion})
	if resp.Error != nil {
		t.Fatal(resp.Error)
	}
	result := resp.Result.(map[string]any)
	if result["protocolVersion"] != protocolVersion {
		t.Fatalf("unexpected protocol version: %v", result["protocolVersion"])
	}
	if _, ok := result["capabilities"].(map[string]any)["tools"]; !ok {
		t.Fatal("tools capability missing")
	}
}

func TestToolsAndSkillContent(t *testing.T) {
	s := newServer()
	listed := call(t, s, "tools/list", map[string]any{})
	tools := listed.Result.(map[string]any)["tools"].([]toolDefinition)
	names := map[string]bool{}
	for _, tool := range tools {
		names[tool.Name] = true
	}
	for _, required := range []string{"os2_skill_list", "os2_skill_get", "os2_search", "os2_cross_build_plan", "warpin_guide", "os2_api_lookup", "os2_api_docs", "os2_environment"} {
		if !names[required] {
			t.Fatalf("tool %s missing", required)
		}
	}
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "warpin-wpi"},
	})
	text := result.Result.(toolResult).Content[0].Text
	if !strings.Contains(text, "0xEBD88320") {
		t.Fatal("WarpIN skill does not document the WarpIN CRC polynomial")
	}
}

func TestSearchAndWarpinGuide(t *testing.T) {
	s := newServer()
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_search", "arguments": map[string]any{"query": "pthread", "limit": 3},
	})
	if strings.Contains(result.Result.(toolResult).Content[0].Text, `"score"`) == false {
		t.Fatal("search did not return scored hits")
	}
	guide := call(t, s, "tools/call", map[string]any{
		"name": "warpin_guide", "arguments": map[string]any{"topic": "exclude-sdk"},
	})
	if !strings.Contains(guide.Result.(toolResult).Content[0].Text, "sdk") {
		t.Fatal("SDK exclusion missing from WarpIN guide")
	}
}

func TestResourcesAndPrompts(t *testing.T) {
	s := newServer()
	resources := call(t, s, "resources/list", map[string]any{})
	uris := map[string]bool{}
	for _, item := range resources.Result.(map[string]any)["resources"].([]map[string]any) {
		uris[item["uri"].(string)] = true
	}
	if !uris["os2://skill/warpin-wpi"] || !uris["os2://api/families"] || !uris["os2://api/books"] {
		t.Fatal("expected resources missing")
	}
	index := call(t, s, "resources/read", map[string]any{"uri": "os2://reference/index"})
	if index.Error != nil || !strings.Contains(index.Result.(map[string]any)["contents"].([]map[string]any)[0]["text"].(string), "ref-file-io") {
		t.Fatal("embedded reference index missing ref-file-io")
	}
	read := call(t, s, "resources/read", map[string]any{"uri": "os2://skill/warpin-wpi"})
	if read.Error != nil || !strings.Contains(read.Result.(map[string]any)["contents"].([]map[string]any)[0]["text"].(string), "<WARPIN") {
		t.Fatal("resource read did not return the WIS example")
	}
	for _, name := range []string{"os2-cross-build", "os2-warpin-package", "os2-api-research", "os2-environment-check", "os2-api-reference"} {
		prompt := call(t, s, "prompts/get", map[string]any{"name": name})
		if prompt.Error != nil {
			t.Fatalf("prompt %s: %v", name, prompt.Error)
		}
	}
}

func TestEnvironmentToolProbesRealPaths(t *testing.T) {
	s := newServer()
	result := call(t, s, "tools/call", map[string]any{"name": "os2_environment", "arguments": map[string]any{}})
	text := result.Result.(toolResult).Content[0].Text
	for _, field := range []string{`"header_roots"`, `"book_root"`, `"target_prefix"`, `"configuration"`} {
		if !strings.Contains(text, field) {
			t.Fatalf("environment report missing %s: %s", field, text)
		}
	}
	// A configured root must be reported with its real file count.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "testhdr.h"), []byte("void test(void);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OS2MCP_HEADER_ROOTS", root)
	configured := call(t, newServer(), "tools/call", map[string]any{"name": "os2_environment", "arguments": map[string]any{}})
	configuredText := configured.Result.(toolResult).Content[0].Text
	if !strings.Contains(configuredText, `"exists": true`) || !strings.Contains(configuredText, `"files": 1`) {
		t.Fatalf("configured header root was not probed: %s", configuredText)
	}
}

func TestAPIDocsReportsAvailability(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "cp1.inf"), []byte("dummy"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newServer()
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_api_docs", "arguments": map[string]any{"query": "cp1", "book_root": root},
	})
	text := result.Result.(toolResult).Content[0].Text
	if !strings.Contains(text, `"available": true`) || !strings.Contains(text, filepath.Join(root, "cp1.inf")) {
		t.Fatalf("installed book not reported: %s", text)
	}
	missing := call(t, s, "tools/call", map[string]any{
		"name": "os2_api_docs", "arguments": map[string]any{"query": "gpi", "book_root": t.TempDir()},
	})
	if !strings.Contains(missing.Result.(toolResult).Content[0].Text, `"available": false`) {
		t.Fatal("missing book must be reported as unavailable")
	}
}

func TestHeaderRootsCanBeConfigured(t *testing.T) {
	dir := t.TempDir()
	header := filepath.Join(dir, "envtest.h")
	content := "APIRET APIENTRY DosEnvMcpTest(PSZ pszName);\n"
	if err := os.WriteFile(header, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OS2MCP_HEADER_ROOTS", dir)
	result := call(t, newServer(), "tools/call", map[string]any{
		"name": "os2_api_lookup", "arguments": map[string]any{"query": "DosEnvMcpTest"},
	})
	text := result.Result.(toolResult).Content[0].Text
	if !strings.Contains(text, "DosEnvMcpTest(") || !strings.Contains(text, header) {
		t.Fatalf("configured header root not used: %s", text)
	}
}

func TestAPILookupUsesRealHeaders(t *testing.T) {
	s := newServer()
	dir := t.TempDir()
	header := filepath.Join(dir, "testdos.h")
	content := "#define INCL_DOS\r\nAPIRET APIENTRY DosMcpTest(PSZ pszName, ULONG ulFlags);\r\n"
	if err := os.WriteFile(header, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_api_lookup",
		"arguments": map[string]any{
			"query": "DosMcpTest", "header_root": dir,
		},
	})
	text := result.Result.(toolResult).Content[0].Text
	if !strings.Contains(text, "DosMcpTest(") || !strings.Contains(text, "APIENTRY") {
		t.Fatalf("API lookup did not return the declaration: %s", text)
	}
}

func TestOfflineAPIBooks(t *testing.T) {
	s := newServer()
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_api_docs", "arguments": map[string]any{"query": "gpi"},
	})
	text := result.Result.(toolResult).Content[0].Text
	if !strings.Contains(text, "gpi1.inf") || !strings.Contains(text, "Gpi*") {
		t.Fatalf("GPI reference book missing: %s", text)
	}
	resource := call(t, s, "resources/read", map[string]any{"uri": "os2://api/books"})
	if !strings.Contains(resource.Result.(map[string]any)["contents"].([]map[string]any)[0]["text"].(string), "cp1.inf") {
		t.Fatal("book resource does not list the Control Program reference")
	}
}

func TestEmbeddedAPIReference(t *testing.T) {
	s := newServer()
	listed := call(t, s, "tools/call", map[string]any{"name": "os2_skill_list", "arguments": map[string]any{}})
	text := listed.Result.(toolResult).Content[0].Text
	for _, id := range []string{"ref-file-io", "ref-calling-convention", "ref-klibc-runtime-glue"} {
		if !strings.Contains(text, id) || !strings.Contains(text, `"kind": "reference"`) {
			t.Fatalf("embedded reference %s missing from skill list", id)
		}
	}
	router := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "api-reference-router"},
	})
	if !strings.Contains(router.Result.(toolResult).Content[0].Text, "ref-file-io") {
		t.Fatal("API reference router does not point at the embedded docs")
	}
	doc := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "ref-calling-convention"},
	})
	body := doc.Result.(toolResult).Content[0].Text
	if !strings.Contains(body, "APIENTRY") || !strings.Contains(body, "[DOC-IBM]") {
		t.Fatal("embedded API reference lost its verified content or provenance tags")
	}
	found := call(t, s, "tools/call", map[string]any{
		"name": "os2_search", "arguments": map[string]any{"query": "DosOpen", "scope": "reference", "limit": 5},
	})
	if strings.Contains(found.Result.(toolResult).Content[0].Text, `"kind": "skill"`) {
		t.Fatal("reference-scoped search returned non-reference skills")
	}
}

func TestSkillSectionFiltering(t *testing.T) {
	s := newServer()
	full := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "ref-file-io"},
	}).Result.(toolResult).Content[0].Text
	section := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "ref-file-io", "section": "Function map"},
	})
	result := section.Result.(toolResult)
	if result.IsError {
		t.Fatalf("section lookup failed: %s", result.Content[0].Text)
	}
	body := result.Content[0].Text
	if !strings.Contains(body, "DosOpen") || len(body) >= len(full) {
		t.Fatal("section filter did not return a focused excerpt")
	}
	missing := call(t, s, "tools/call", map[string]any{
		"name": "os2_skill_get", "arguments": map[string]any{"skill": "ref-file-io", "section": "no-such-heading"},
	})
	if !missing.Result.(toolResult).IsError || !strings.Contains(missing.Result.(toolResult).Content[0].Text, "available headings") {
		t.Fatal("unknown section must list available headings")
	}
}

func TestUnknownMethodAndTool(t *testing.T) {
	s := newServer()
	if resp := call(t, s, "does/not/exist", map[string]any{}); resp.Error == nil || resp.Error.Code != -32601 {
		t.Fatal("unknown method was not reported")
	}
	result := call(t, s, "tools/call", map[string]any{
		"name": "os2_api_lookup", "arguments": map[string]any{"query": ""},
	})
	if result.Result.(toolResult).Content[0].Text != "[]" {
		t.Fatal("empty API query should return an empty list")
	}
}
