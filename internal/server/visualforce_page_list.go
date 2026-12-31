package server

import (
	"html/template"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

var visualforcePageListTemplate = template.Must(template.New("visualforce-page-list").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Visualforce pages</title>
<style>
:root { color-scheme: light dark; }
body { font: 16px/1.5 system-ui, sans-serif; max-width: 42rem; margin: 3rem auto; padding: 0 1rem; }
li { margin: .25rem 0; }
</style>
</head>
<body>
<h1>Visualforce pages</h1>
{{if .}}<ul>
{{range .}}<li><a href="{{.}}">{{.}}</a></li>
{{end}}</ul>{{else}}<p>This project has no Visualforce pages.</p>{{end}}
</body>
</html>
`))

// VisualforcePageRoutes returns the local address of every page in the project,
// sorted by name.
func VisualforcePageRoutes(p project.Project) []string {
	pages := make([]string, 0, len(p.VisualforcePageFiles))
	seen := make(map[string]bool, len(p.VisualforcePageFiles))
	for _, file := range p.VisualforcePageFiles {
		name := filepath.Base(file)
		name = strings.TrimSuffix(name, ".page-meta.xml")
		name = strings.TrimSuffix(name, ".page")
		if strings.TrimSpace(name) == "" {
			continue
		}
		route := "/apex/" + name
		if !seen[route] {
			pages = append(pages, route)
			seen[route] = true
		}
	}
	sort.Strings(pages)
	return pages
}

// handleVisualforcePageList serves /apex, the start page of a local preview
// with more than one page.
func (s *Server) handleVisualforcePageList(w http.ResponseWriter) {
	setDevNoStore(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	var page strings.Builder
	_ = visualforcePageListTemplate.Execute(&page, VisualforcePageRoutes(s.Source.Project))
	_, _ = io.WriteString(w, s.withReloadNotice(page.String()))
}
