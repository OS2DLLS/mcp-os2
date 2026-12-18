package main

import (
	"fmt"
	"strings"
)

type markdownHeading struct {
	Title string
	Level int
	Line  int
}

// headings lists ATX headings with their 1-based source line.
func headings(content string) []markdownHeading {
	result := []markdownHeading{}
	for index, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		level := 0
		for level < len(trimmed) && trimmed[level] == '#' {
			level++
		}
		if level == 0 || level >= len(trimmed) || trimmed[level] != ' ' {
			continue
		}
		result = append(result, markdownHeading{
			Title: strings.TrimSpace(trimmed[level:]),
			Level: level,
			Line:  index + 1,
		})
	}
	return result
}

// skillSection returns only the sections whose heading matches section.
// Large reference docs are embedded to make the server self-contained, but a
// caller should not have to pull a 400 KB document into context to read one
// function table. A section ends at the next heading of the same or higher
// level. When nothing matches, the available headings are returned as an
// error so the caller can refine the request instead of guessing.
func skillSection(content, section string) (string, error) {
	query := strings.Fields(strings.ToLower(section))
	if len(query) == 0 {
		return content, nil
	}
	all := headings(content)
	lines := strings.Split(content, "\n")
	matches := []string{}
	available := make([]string, 0, len(all))
	for index, heading := range all {
		if len(available) < 80 {
			available = append(available, strings.Repeat("#", heading.Level)+" "+heading.Title)
		}
		headingText := strings.ToLower(heading.Title)
		matchesHeading := true
		for _, token := range query {
			if !strings.Contains(headingText, token) {
				matchesHeading = false
				break
			}
		}
		if !matchesHeading {
			continue
		}
		end := len(lines)
		for _, next := range all[index+1:] {
			if next.Level <= heading.Level {
				end = next.Line - 1
				break
			}
		}
		matches = append(matches, strings.TrimSpace(strings.Join(lines[heading.Line-1:end], "\n")))
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no section matching %q; available headings:\n%s", section, strings.Join(available, "\n"))
	}
	return strings.Join(matches, "\n\n---\n\n"), nil
}
