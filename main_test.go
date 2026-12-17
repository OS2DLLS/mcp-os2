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
	for _, required := range []string{"os2_skill_list", "os2_skill_get", "os2_search", "os2_cross_build_plan", "warpin_guide", "os2_api_lookup", "os2_api_docs"} {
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
	read := call(t, s, "resources/read", map[string]any{"uri": "os2://skill/warpin-wpi"})
	if read.Error != nil || !strings.Contains(read.Result.(map[string]any)["contents"].([]map[string]any)[0]["text"].(string), "<WARPIN") {
		t.Fatal("resource read did not return the WIS example")
	}
	prompt := call(t, s, "prompts/get", map[string]any{"name": "os2-cross-build"})
	if prompt.Error != nil {
		t.Fatal(prompt.Error)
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
