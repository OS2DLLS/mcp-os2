// Command os2mcp exposes curated OS/2 cross-compilation, WarpIN and OS/2 API
// knowledge over MCP stdio. It intentionally depends only on the Go standard
// library so it can be built inside the existing Nix host environment.
package main

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

//go:embed skills/*.md
var skillFiles embed.FS

// Verified, source-tagged OS/2 API reference vendored from
// github.com/phaelonimaire/claude-os2-toolkit (MIT). It is compiled into the
// binary so API questions never require network or an external checkout.
//
//go:embed os2ref/*.md
var referenceFiles embed.FS

const protocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type textContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content []textContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type server struct {
	skills []Skill
	api    *apiIndex
	tools  []toolDefinition
}

func newServer() *server {
	s := &server{skills: loadSkills(), api: newAPIIndex()}
	s.tools = []toolDefinition{
		{
			Name:        "os2_skill_list",
			Description: "List all bundled OS/2 knowledge skills with IDs and descriptions.",
			InputSchema: objectSchema(nil, nil),
		},
		{
			Name:        "os2_skill_get",
			Description: "Return the full text of one OS/2 skill document.",
			InputSchema: objectSchema(map[string]any{
				"skill":   map[string]any{"type": "string", "description": "skill ID from os2_skill_list"},
				"section": map[string]any{"type": "string", "description": "optional heading substring; return only that section of a large reference doc"},
			}, []string{"skill"}),
		},
		{
			Name:        "os2_search",
			Description: "Full-text search across all bundled OS/2 skills and the embedded API reference.",
			InputSchema: objectSchema(map[string]any{
				"query": map[string]any{"type": "string", "description": "keyword or phrase"},
				"limit": map[string]any{"type": "integer", "description": "maximum number of hits (default 8)"},
				"scope": map[string]any{"type": "string", "description": "all, skill or reference (default all)", "enum": []string{"all", "skill", "reference"}},
			}, []string{"query"}),
		},
		{
			Name:        "os2_cross_build_plan",
			Description: "Ordered commands to build the OS/2 cross toolchain from the OS2DLLS GitHub repositories and to cross-build a Qt application.",
			InputSchema: objectSchema(map[string]any{
				"stage": map[string]any{
					"type":        "string",
					"description": "clone, shell, bootstrap, app, verify or all",
					"enum":        []string{"clone", "shell", "bootstrap", "app", "verify", "all"},
				},
			}, nil),
		},
		{
			Name:        "warpin_guide",
			Description: "WarpIN/WPI packaging rules: format, WIS script, runtime dependencies, verification and SDK exclusion.",
			InputSchema: objectSchema(map[string]any{
				"topic": map[string]any{
					"type":        "string",
					"description": "format, wis, dependencies, verify, exclude-sdk or all",
					"enum":        []string{"format", "wis", "dependencies", "verify", "exclude-sdk", "all"},
				},
			}, nil),
		},
		{
			Name:        "os2_api_lookup",
			Description: "Look up OS/2 API declarations in the installed OS/2 Toolkit and kLIBC headers (Dos*, Win*, Gpi*, Dev*, Vio*, kLIBC, ...).",
			InputSchema: objectSchema(map[string]any{
				"query":       map[string]any{"type": "string", "description": "function name or substring"},
				"limit":       map[string]any{"type": "integer", "description": "maximum number of declarations (default 20)"},
				"header_root": map[string]any{"type": "string", "description": "optional extra header directory"},
			}, []string{"query"}),
		},
		{
			Name:        "os2_api_docs",
			Description: "Find the offline IBM OS/2 Toolkit reference book (INF/HTML) that documents an API family; each result reports whether the book is actually installed.",
			InputSchema: objectSchema(map[string]any{
				"query":     map[string]any{"type": "string", "description": "family or keyword, e.g. Gpi, PM, sockets"},
				"limit":     map[string]any{"type": "integer", "description": "maximum number of books (default 20)"},
				"book_root": map[string]any{"type": "string", "description": "optional directory containing the INF/HTML books"},
			}, nil),
		},
		{
			Name:        "os2_environment",
			Description: "Probe the local OS/2 header roots, Toolkit books and target prefix; report what is available and how to configure it.",
			InputSchema: objectSchema(nil, nil),
		},
	}
	return s
}

func objectSchema(properties map[string]any, required []string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	return map[string]any{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
}

func (s *server) handle(req rpcRequest) *rpcResponse {
	if strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}

	var result any
	var rpcErr *rpcError

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		version := params.ProtocolVersion
		if version == "" {
			version = protocolVersion
		}
		result = map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools":     map[string]any{"listChanged": false},
				"resources": map[string]any{"listChanged": false},
				"prompts":   map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{"name": "os2mcp", "version": "1.0.0"},
		}
	case "ping":
		result = map[string]any{}
	case "tools/list":
		result = map[string]any{"tools": s.tools}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			rpcErr = &rpcError{Code: -32602, Message: "invalid tool arguments: " + err.Error()}
		} else {
			out, err := s.callTool(params.Name, params.Arguments)
			if err != nil {
				result = toolResult{
					Content: []textContent{{Type: "text", Text: err.Error()}},
					IsError: true,
				}
			} else {
				result = toolResult{Content: []textContent{{Type: "text", Text: out}}}
			}
		}
	case "resources/list":
		result = map[string]any{"resources": s.resources()}
	case "resources/read":
		var params struct {
			URI string `json:"uri"`
		}
		_ = json.Unmarshal(req.Params, &params)
		text, err := s.readResource(params.URI)
		if err != nil {
			rpcErr = &rpcError{Code: -32002, Message: err.Error()}
		} else {
			result = map[string]any{"contents": []map[string]any{{
				"uri": params.URI, "mimeType": "text/markdown", "text": text,
			}}}
		}
	case "prompts/list":
		result = map[string]any{"prompts": s.prompts()}
	case "prompts/get":
		var params struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(req.Params, &params)
		text, err := s.prompt(params.Name)
		if err != nil {
			rpcErr = &rpcError{Code: -32602, Message: err.Error()}
		} else {
			result = map[string]any{"messages": []map[string]any{{
				"role": "user", "content": map[string]any{"type": "text", "text": text},
			}}}
		}
	default:
		rpcErr = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}

	return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rpcErr}
}

func (s *server) callTool(name string, args map[string]any) (string, error) {
	switch name {
	case "os2_skill_list":
		return asJSON(s.skillSummaries()), nil
	case "os2_skill_get":
		id, _ := args["skill"].(string)
		section, _ := args["section"].(string)
		skill, ok := s.skillByID(id)
		if !ok {
			return "", fmt.Errorf("unknown skill %q", id)
		}
		if section == "" {
			return skill.Content, nil
		}
		return skillSection(skill.Content, section)
	case "os2_search":
		query, _ := args["query"].(string)
		limit := intArg(args, "limit", 8)
		scope, _ := args["scope"].(string)
		return asJSON(s.searchSkills(query, limit, scope)), nil
	case "os2_cross_build_plan":
		stage, _ := args["stage"].(string)
		return crossBuildPlan(stage), nil
	case "warpin_guide":
		topic, _ := args["topic"].(string)
		return warpinGuide(topic), nil
	case "os2_api_lookup":
		query, _ := args["query"].(string)
		limit := intArg(args, "limit", 20)
		root, _ := args["header_root"].(string)
		hits, err := s.api.search(query, limit, root)
		if err != nil {
			return "", err
		}
		return asJSON(hits), nil
	case "os2_api_docs":
		query, _ := args["query"].(string)
		limit := intArg(args, "limit", 20)
		root, _ := args["book_root"].(string)
		return asJSON(apiDocs(query, limit, root)), nil
	case "os2_environment":
		return asJSON(environment()), nil
	default:
		return "", fmt.Errorf("unknown tool %q", name)
	}
}

func intArg(args map[string]any, key string, fallback int) int {
	value, ok := args[key]
	if !ok {
		return fallback
	}
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}

func asJSON(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", value)
	}
	return string(data)
}

func main() {
	srv := newServer()
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)

	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			resp := rpcResponse{
				JSONRPC: "2.0",
				ID:      nil,
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			}
			_ = encoder.Encode(resp)
			continue
		}
		if resp := srv.handle(req); resp != nil {
			if err := encoder.Encode(resp); err != nil {
				fmt.Fprintln(os.Stderr, "os2mcp: write failed:", err)
				os.Exit(1)
			}
		}
	}
	if err := scanner.Err(); err != nil && err != io.EOF {
		fmt.Fprintln(os.Stderr, "os2mcp:", err)
	}
}
