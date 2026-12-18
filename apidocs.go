package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type apiBook struct {
	File      string `json:"file"`
	Title     string `json:"title"`
	Family    string `json:"family"`
	Path      string `json:"path"`
	URL       string `json:"documentation_url"`
	Available bool   `json:"available"`
}

const bookRoot = "/data/os2tk45/book"

const edm2ToolkitDocs = "https://www.edm2.com/index.php/IBM_OS/2_Toolkit_Documentation"

var apiBooks = []apiBook{
	{"cp1.inf", "Control Program Reference, volume 1", "Dos* files, memory, processes", bookRoot, edm2ToolkitDocs, false},
	{"cp2.inf", "Control Program Reference, volume 2", "Dos* semaphores, queues, threads", bookRoot, edm2ToolkitDocs, false},
	{"cp3.inf", "Control Program Reference, volume 3", "Dos* subsystems, NLS, DLLs", bookRoot, edm2ToolkitDocs, false},
	{"pm1.inf", "Presentation Manager Programming Guide", "Win* windowing basics", bookRoot, edm2ToolkitDocs, false},
	{"pm2.inf", "Presentation Manager Programming Guide", "Win* messages and input", bookRoot, edm2ToolkitDocs, false},
	{"pm3.inf", "Presentation Manager Programming Guide", "Win* dialogs and controls", bookRoot, edm2ToolkitDocs, false},
	{"pm4.inf", "Presentation Manager Reference", "Win* API reference", bookRoot, edm2ToolkitDocs, false},
	{"pm5.inf", "Presentation Manager Reference", "Win* API reference", bookRoot, edm2ToolkitDocs, false},
	{"gpi1.inf", "GPI Programming Guide", "Gpi* graphics basics", bookRoot, edm2ToolkitDocs, false},
	{"gpi2.inf", "GPI Programming Guide", "Gpi* drawing and attributes", bookRoot, edm2ToolkitDocs, false},
	{"gpi3.inf", "GPI Reference", "Gpi* API reference", bookRoot, edm2ToolkitDocs, false},
	{"gpi4.inf", "GPI Reference", "Gpi* API reference", bookRoot, edm2ToolkitDocs, false},
	{"somref.inf", "SOM Reference", "SOM* System Object Model", bookRoot, edm2ToolkitDocs, false},
	{"somguide.inf", "SOM Programming Guide", "SOM objects and IDL", bookRoot, edm2ToolkitDocs, false},
	{"xpg4ref.inf", "XPG4 C Library Reference", "kLIBC/EMX POSIX layer", bookRoot, edm2ToolkitDocs, false},
	{"tcppr.inf", "TCP/IP Programmer's Reference", "sockets, TCP/IP", bookRoot, edm2ToolkitDocs, false},
	{"winsoc11.inf", "Winsock 1.1 Reference", "sockets compatibility", bookRoot, edm2ToolkitDocs, false},
	{"rexxpg.inf", "REXX Programming Guide", "Rexx* APIs", bookRoot, edm2ToolkitDocs, false},
	{"open32.inf", "Open32 Reference", "Windows-to-OS/2 compatibility APIs", bookRoot, edm2ToolkitDocs, false},
	{"mmref1.inf", "MMPM/2 Reference", "multimedia APIs", bookRoot, edm2ToolkitDocs, false},
	{"mmref2.inf", "MMPM/2 Reference", "multimedia APIs", bookRoot, edm2ToolkitDocs, false},
	{"mmref3.inf", "MMPM/2 Reference", "multimedia APIs", bookRoot, edm2ToolkitDocs, false},
	{"wpsguide.inf", "Workplace Shell Guide", "WPS objects and folders", bookRoot, edm2ToolkitDocs, false},
	{"wps1.inf", "Workplace Shell Reference", "WPS API", bookRoot, edm2ToolkitDocs, false},
	{"wps2.inf", "Workplace Shell Reference", "WPS API", bookRoot, edm2ToolkitDocs, false},
	{"wps3.inf", "Workplace Shell Reference", "WPS API", bookRoot, edm2ToolkitDocs, false},
	{"toolsref.inf", "Toolkit Tools Reference", "Prf* profiler, build tools", bookRoot, edm2ToolkitDocs, false},
	{"ipfref.inf", "IPF Reference", "online help and INF format", bookRoot, edm2ToolkitDocs, false},
	{"usetlkt.inf", "Using the OS/2 Toolkit", "toolkit overview", bookRoot, edm2ToolkitDocs, false},
	{"omfref.htm", "OMF Reference", "OMF object format", bookRoot, edm2ToolkitDocs, false},
	{"lxref.htm", "LX/LE format reference", "OS/2 executable format", bookRoot, edm2ToolkitDocs, false},
	{"uniapi.htm", "Unicode API reference", "Unicode and code pages", bookRoot, edm2ToolkitDocs, false},
	{"oglbase.inf", "OpenGL Reference", "OpenGL OS/2 port", bookRoot, edm2ToolkitDocs, false},
}

func apiDocs(query string, limit int, root string) []apiBook {
	if limit <= 0 {
		limit = 20
	}
	if root == "" {
		root = configuredBookRoot()
	}
	query = strings.ToLower(strings.TrimSpace(query))
	matches := []apiBook{}
	for _, book := range apiBooks {
		if query != "" {
			haystack := strings.ToLower(book.File + " " + book.Title + " " + book.Family)
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		book.Path = filepath.Join(root, book.File)
		_, err := os.Stat(book.Path)
		book.Available = err == nil
		matches = append(matches, book)
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].File < matches[j].File })
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches
}

func apiDocsResource() string {
	root := configuredBookRoot()
	books := apiDocs("", len(apiBooks), root)
	available := 0
	for _, book := range books {
		if book.Available {
			available++
		}
	}
	var b strings.Builder
	b.WriteString("# Offline OS/2 API documentation\n\n")
	b.WriteString(fmt.Sprintf("Book root: `%s`. %d of %d known books are present on this host.\n\n", root, available, len(books)))
	if available == 0 {
		b.WriteString("No Toolkit books are installed here. Point `OS2MCP_BOOK_ROOT` at a directory ")
		b.WriteString("containing the INF/HTML books, or pass `book_root` to `os2_api_docs`. ")
		b.WriteString("`os2_api_docs` reports `available: false` for books that are not installed.\n\n")
	}
	b.WriteString("Use `os2_api_docs` to find the relevant book for an API family, then ")
	b.WriteString("`os2_api_lookup` for the exact declaration in a header.\n\n")
	b.WriteString("| Family | Books | Online reference |\n|---|---|---|\n")
	b.WriteString("| Dos* Control Program | cp1.inf, cp2.inf, cp3.inf | https://www.edm2.com/os2api/ |\n")
	b.WriteString("| Win* Presentation Manager | pm1.inf - pm5.inf | https://www.edm2.com/index.php/IBM_OS/2_Warp_Development_Manuals |\n")
	b.WriteString("| Gpi* graphics | gpi1.inf - gpi4.inf | https://www.edm2.com/index.php/IBM_OS/2_Toolkit_Documentation |\n")
	b.WriteString("| SOM | somref.inf, somguide.inf | https://www.edm2.com/index.php/IBM_OS/2_Toolkit_Documentation |\n")
	b.WriteString("| kLIBC / C library | xpg4ref.inf | https://github.com/bitwiseworks/libc |\n")
	b.WriteString("| Sockets | tcppr.inf, winsoc11.inf | https://www.edm2.com/os2api/ |\n")
	b.WriteString("| MMPM/2, REXX, WPS, OMF/LX | mmref*.inf, rexxpg.inf, wps*.inf, omfref.htm, lxref.htm | https://www.edm2.com/index.php/IBM_OS/2_Warp_Development_Manuals |\n\n")
	b.WriteString("Online archives: https://archive.org/details/ToolkitDocs1 and ")
	b.WriteString("https://archive.org/details/IBMOS2Warp4ToolkitDocuments2\n")
	return b.String()
}
