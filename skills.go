package main

import (
	"embed"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type Skill struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Content     string `json:"-"`
}

type skillSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
}

type searchHit struct {
	Skill   string `json:"skill"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Line    int    `json:"line"`
	Snippet string `json:"snippet"`
	Score   int    `json:"score"`
}

func loadSkills() []Skill {
	skills := loadSkillFS(skillFiles, "skills", "", "skill")
	// The API reference is vendored into the binary: answering an OS/2 API
	// question needs neither the upstream GitHub repo nor installed INF books.
	skills = append(skills, loadSkillFS(referenceFiles, "os2ref", "ref-", "reference")...)
	sort.Slice(skills, func(i, j int) bool { return skills[i].ID < skills[j].ID })
	return skills
}

func loadSkillFS(files embed.FS, dir, prefix, kind string) []Skill {
	entries, err := files.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	result := make([]Skill, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := files.ReadFile(dir + "/" + entry.Name())
		if err != nil {
			panic(err)
		}
		content := strings.ReplaceAll(string(data), "\r\n", "\n")
		title, description := skillMetadata(content)
		result = append(result, Skill{
			ID:    prefix + strings.TrimSuffix(entry.Name(), ".md"),
			Title: title, Description: description, Kind: kind, Content: content,
		})
	}
	return result
}

func skillMetadata(content string) (string, string) {
	lines := strings.Split(content, "\n")
	title := ""
	description := ""
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if title == "" && strings.HasPrefix(trimmed, "# ") {
			title = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			continue
		}
		if title != "" && !strings.HasPrefix(trimmed, "#") {
			description = trimmed
			break
		}
	}
	if title == "" {
		title = "OS/2 skill"
	}
	if index := strings.Index(description, ". "); index > 0 && index < 200 {
		description = description[:index+1]
	} else if len(description) > 200 {
		description = strings.TrimSpace(description[:197]) + "..."
	}
	return title, description
}

func (s *server) skillByID(id string) (Skill, bool) {
	for _, skill := range s.skills {
		if skill.ID == id || filepath.Base(skill.ID) == filepath.Base(id) {
			return skill, true
		}
	}
	return Skill{}, false
}

func (s *server) skillSummaries() []skillSummary {
	result := make([]skillSummary, 0, len(s.skills))
	for _, skill := range s.skills {
		result = append(result, skillSummary{
			ID: skill.ID, Title: skill.Title, Description: skill.Description, Kind: skill.Kind,
		})
	}
	return result
}

func (s *server) searchSkills(query string, limit int, scope string) []searchHit {
	if limit <= 0 {
		limit = 8
	}
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []searchHit{}
	}
	tokens := strings.Fields(query)
	hits := []searchHit{}
	for _, skill := range s.skills {
		if scope == "skill" && skill.Kind != "skill" {
			continue
		}
		if scope == "reference" && skill.Kind != "reference" {
			continue
		}
		lines := strings.Split(skill.Content, "\n")
		for i, line := range lines {
			lower := strings.ToLower(line)
			score := 0
			for _, token := range tokens {
				if strings.Contains(lower, token) {
					score++
				}
			}
			if score == 0 {
				continue
			}
			if strings.Contains(strings.ToLower(skill.Title), tokens[0]) {
				score += 2
			}
			snippet := strings.TrimSpace(line)
			if len(snippet) > 240 {
				snippet = snippet[:240] + "..."
			}
			hits = append(hits, searchHit{
				Skill: skill.ID, Title: skill.Title, Kind: skill.Kind, Line: i + 1,
				Snippet: snippet, Score: score,
			})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func (s *server) resources() []map[string]any {
	result := make([]map[string]any, 0, len(s.skills)+2)
	for _, skill := range s.skills {
		result = append(result, map[string]any{
			"uri":         "os2://skill/" + skill.ID,
			"name":        skill.Title,
			"description": skill.Description,
			"mimeType":    "text/markdown",
		})
	}
	result = append(result,
		map[string]any{
			"uri":         "os2://api/families",
			"name":        "OS/2 API families",
			"description": "Overview of OS/2 API families and documentation sources",
			"mimeType":    "text/markdown",
		},
		map[string]any{
			"uri":         "os2://api/books",
			"name":        "Offline OS/2 API reference books",
			"description": "IBM Warp4 Toolkit INF/HTML books installed under /data/os2tk45/book",
			"mimeType":    "text/markdown",
		},
		map[string]any{
			"uri":         "os2://environment",
			"name":        "OS/2 build environment",
			"description": "Repository URLs, paths and environment variables of the cross-build workspace",
			"mimeType":    "text/markdown",
		},
		map[string]any{
			"uri":         "os2://reference/index",
			"name":        "Embedded OS/2 API reference index",
			"description": "All API reference docs compiled into this server; no external repository needed",
			"mimeType":    "text/markdown",
		},
	)
	return result
}

func (s *server) readResource(uri string) (string, error) {
	switch {
	case strings.HasPrefix(uri, "os2://skill/"):
		id := strings.TrimPrefix(uri, "os2://skill/")
		skill, ok := s.skillByID(id)
		if !ok {
			return "", fmt.Errorf("unknown resource %q", uri)
		}
		return skill.Content, nil
	case uri == "os2://api/families":
		skill, _ := s.skillByID("os2-api-map")
		return skill.Content, nil
	case uri == "os2://api/books":
		return apiDocsResource(), nil
	case uri == "os2://environment":
		return environmentResource(), nil
	case uri == "os2://reference/index":
		var b strings.Builder
		b.WriteString("# Embedded OS/2 API reference\n\n")
		b.WriteString("These `ref-*` skills are compiled into os2mcp. Use `os2_skill_get` with the ID, ")
		b.WriteString("and its optional `section` argument for large docs. Every fact in the corpus ")
		b.WriteString("carries a provenance tag such as [DOC-IBM], [OBS-RE], [OBS], [INF] or [SRC].\n\n")
		for _, skill := range s.skills {
			if skill.Kind != "reference" || skill.ID == "ref-README" {
				continue
			}
			b.WriteString("- `" + skill.ID + "` - " + skill.Title + ": " + skill.Description + "\n")
		}
		return b.String(), nil
	default:
		return "", fmt.Errorf("unknown resource %q", uri)
	}
}
