package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Runtime configuration. The MCP server used to hard-code paths to a fully
// provisioned OS/2 workspace. When those paths are absent (a fresh checkout,
// another host, a container), lookups silently returned empty results and the
// documentation claimed books existed that were not installed. All roots are
// now probed at runtime and can be overridden with OS2MCP_* variables.

const (
	defaultHeaderRootA = "/data/os2tk45/h"
	defaultHeaderRootB = "/data/os2emx/i686-pc-os2-emx/include"
	defaultBookRoot    = "/data/os2tk45/book"
	defaultPrefix      = "/data/os2emx"
)

func splitPaths(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == ':' || r == ';' })
	result := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		part = filepath.Clean(part)
		if !seen[part] {
			seen[part] = true
			result = append(result, part)
		}
	}
	return result
}

// headerRoots returns the roots os2_api_lookup searches. OS2MCP_HEADER_ROOTS
// replaces the defaults (colon- or semicolon-separated); an explicit extra
// root from a tool call is appended.
func headerRoots(extra string) []string {
	roots := splitPaths(os.Getenv("OS2MCP_HEADER_ROOTS"))
	if len(roots) == 0 {
		roots = []string{defaultHeaderRootA, defaultHeaderRootB}
	}
	if extra != "" {
		for _, root := range splitPaths(extra) {
			found := false
			for _, existing := range roots {
				if existing == root {
					found = true
					break
				}
			}
			if !found {
				roots = append(roots, root)
			}
		}
	}
	return roots
}

func configuredBookRoot() string {
	if root := splitPaths(os.Getenv("OS2MCP_BOOK_ROOT")); len(root) > 0 {
		return root[0]
	}
	return defaultBookRoot
}

func targetPrefix() string {
	if prefix := splitPaths(os.Getenv("OS2MCP_PREFIX")); len(prefix) > 0 {
		return prefix[0]
	}
	return defaultPrefix
}

type pathInfo struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Files  int    `json:"files,omitempty"`
	Note   string `json:"note,omitempty"`
}

func probeDir(path, extension string) pathInfo {
	info := pathInfo{Path: path}
	entries, err := os.ReadDir(path)
	if err != nil {
		info.Note = "not available: " + err.Error()
		return info
	}
	info.Exists = true
	if extension != "" {
		for _, entry := range entries {
			if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), extension) {
				info.Files++
			}
		}
	} else {
		info.Files = len(entries)
	}
	return info
}

type environmentReport struct {
	HeaderRoots []pathInfo        `json:"header_roots"`
	BookRoot    pathInfo          `json:"book_root"`
	Prefix      pathInfo          `json:"target_prefix"`
	Config      map[string]string `json:"configuration"`
	Note        string            `json:"note"`
}

// environment builds a truthful snapshot of the local OS/2 data sources.
func environment() environmentReport {
	config := map[string]string{}
	for _, key := range []string{"OS2MCP_HEADER_ROOTS", "OS2MCP_BOOK_ROOT", "OS2MCP_PREFIX"} {
		if value := os.Getenv(key); value != "" {
			config[key] = value
		}
	}
	books := probeDir(configuredBookRoot(), ".inf")
	if html := probeDir(configuredBookRoot(), ".htm"); html.Exists {
		books.Files += html.Files
		books.Note = "counts .inf and .htm files at the top level"
	}
	return environmentReport{
		HeaderRoots: func() []pathInfo {
			result := []pathInfo{}
			for _, root := range headerRoots("") {
				result = append(result, probeDir(root, ".h"))
			}
			return result
		}(),
		BookRoot: books,
		Prefix:   probeDir(targetPrefix(), ""),
		Config:   config,
		Note:     "Set OS2MCP_HEADER_ROOTS, OS2MCP_BOOK_ROOT and OS2MCP_PREFIX to point at an installed OS/2 Toolkit / target prefix. Missing paths are reported, never assumed.",
	}
}
