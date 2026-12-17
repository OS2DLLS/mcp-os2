package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type apiEntry struct {
	Name      string `json:"name"`
	Signature string `json:"signature"`
	Return    string `json:"return"`
	Args      string `json:"args"`
	Header    string `json:"header"`
	Line      int    `json:"line"`
}

type apiIndex struct {
	once    sync.Once
	entries []apiEntry
	err     error
}

func newAPIIndex() *apiIndex { return &apiIndex{} }

var (
	blockCommentRE = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineCommentRE  = regexp.MustCompile(`(?m)//.*$`)
	preprocessorRE = regexp.MustCompile(`(?m)^[ 	]*#.*$`)
	spaceRE        = regexp.MustCompile(`\s+`)
	declRE         = regexp.MustCompile(`(?P<ret>[A-Za-z_][A-Za-z0-9_:* \t]*?)\s+(?:(?P<conv>APIENTRY|EXPENTRY|Cdecl|PASCAL)\s+)?(?P<name>[A-Za-z_][A-Za-z0-9_]*)\s*\((?P<args>[^()]*)\)\s*$`)
	skipWords      = map[string]bool{"if": true, "while": true, "for": true, "switch": true, "sizeof": true, "return": true, "defined": true}
)

func (idx *apiIndex) roots(extra string) []string {
	roots := []string{"/data/os2tk45/h", "/data/os2emx/i686-pc-os2-emx/include"}
	if extra != "" {
		roots = append(roots, extra)
	}
	return roots
}

func (idx *apiIndex) all(extra string) ([]apiEntry, error) {
	idx.once.Do(func() {
		for _, root := range idx.roots(extra) {
			if err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil // an unavailable optional root must not break lookup
				}
				if info.IsDir() || !strings.EqualFold(filepath.Ext(path), ".h") {
					return nil
				}
				entries, readErr := parseHeader(path)
				if readErr != nil {
					return nil
				}
				idx.entries = append(idx.entries, entries...)
				return nil
			}); err != nil {
				idx.err = err
				return
			}
		}
		sort.Slice(idx.entries, func(i, j int) bool {
			if idx.entries[i].Name == idx.entries[j].Name {
				return idx.entries[i].Header < idx.entries[j].Header
			}
			return idx.entries[i].Name < idx.entries[j].Name
		})
	})
	if idx.err != nil {
		return nil, idx.err
	}
	if extra == "" {
		return idx.entries, nil
	}
	// An explicitly requested extra root is not cached; index it now.
	extraEntries := []apiEntry{}
	_ = filepath.Walk(extra, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.EqualFold(filepath.Ext(path), ".h") {
			if entries, readErr := parseHeader(path); readErr == nil {
				extraEntries = append(extraEntries, entries...)
			}
		}
		return nil
	})
	return append(append([]apiEntry{}, idx.entries...), extraEntries...), nil
}

func parseHeader(path string) ([]apiEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	clean := blockCommentRE.ReplaceAllString(text, "")
	clean = lineCommentRE.ReplaceAllString(clean, "")
	clean = preprocessorRE.ReplaceAllString(clean, "")
	result := []apiEntry{}
	for _, statement := range strings.Split(clean, ";") {
		if strings.Contains(statement, "#define") || strings.Contains(statement, "typedef") {
			continue
		}
		normalized := spaceRE.ReplaceAllString(strings.TrimSpace(statement), " ")
		if len(normalized) > 600 || !strings.Contains(normalized, "(") {
			continue
		}
		match := declRE.FindStringSubmatch(normalized)
		if match == nil {
			continue
		}
		groups := map[string]string{}
		for i, name := range declRE.SubexpNames() {
			if name != "" {
				groups[name] = match[i]
			}
		}
		name := groups["name"]
		ret := strings.TrimSpace(groups["ret"])
		if skipWords[name] || len(ret) > 80 || strings.ContainsAny(ret, "{}=") {
			continue
		}
		conv := groups["conv"]
		signature := name + "(" + strings.TrimSpace(groups["args"]) + ")"
		if conv != "" {
			signature = ret + " " + conv + " " + signature
		} else {
			signature = ret + " " + signature
		}
		result = append(result, apiEntry{
			Name: name, Signature: signature, Return: ret,
			Args:   strings.TrimSpace(groups["args"]),
			Header: path, Line: findDeclarationLine(lines, name),
		})
	}
	return result, nil
}

func findDeclarationLine(lines []string, name string) int {
	needle := name + "("
	for i, line := range lines {
		if strings.Contains(line, needle) && !strings.HasPrefix(strings.TrimSpace(line), "/*") {
			return i + 1
		}
	}
	for i, line := range lines {
		if strings.Contains(line, name) {
			return i + 1
		}
	}
	return 0
}

func (idx *apiIndex) search(query string, limit int, extra string) ([]apiEntry, error) {
	if limit <= 0 {
		limit = 20
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return []apiEntry{}, nil
	}
	entries, err := idx.all(extra)
	if err != nil {
		return nil, err
	}
	lowerQuery := strings.ToLower(query)
	prefix := strings.TrimSuffix(lowerQuery, "*")
	scored := make([]apiEntry, 0)
	seen := map[string]bool{}
	for _, entry := range entries {
		key := entry.Name + "|" + entry.Header
		if seen[key] {
			continue
		}
		name := strings.ToLower(entry.Name)
		if name == lowerQuery || (strings.HasSuffix(lowerQuery, "*") && strings.HasPrefix(name, prefix)) {
			seen[key] = true
			scored = append([]apiEntry{entry}, scored...)
			continue
		}
		if strings.Contains(name, lowerQuery) || strings.Contains(strings.ToLower(entry.Signature), lowerQuery) {
			seen[key] = true
			scored = append(scored, entry)
		}
	}
	if len(scored) > limit {
		scored = scored[:limit]
	}
	return scored, nil
}

func (idx *apiIndex) describe() string {
	entries, err := idx.all("")
	if err != nil {
		return fmt.Sprintf("API index unavailable: %v", err)
	}
	names := map[string]bool{}
	for _, entry := range entries {
		names[entry.Name] = true
	}
	return fmt.Sprintf("indexed %d declarations (%d unique names)", len(entries), len(names))
}
