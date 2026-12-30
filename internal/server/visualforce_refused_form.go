package server

import (
	"fmt"
	"html"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// writeRefusedVisualforceForm answers a browser whose form the server no longer
// accepts. The browser leaves the form and does not cache it, so this page is
// the only place left for what was typed. The values start hidden because one
// of them can be a password.
func writeRefusedVisualforceForm(w http.ResponseWriter, err error, values map[string]string) {
	var typed strings.Builder
	for _, name := range slices.Sorted(maps.Keys(values)) {
		value := values[name]
		if value == "" || strings.HasPrefix(name, "__vf") || strings.HasPrefix(name, "com.salesforce.visualforce.") {
			continue
		}
		fmt.Fprintf(&typed, "<dt>%s</dt><dd><pre>%s</pre></dd>", html.EscapeString(name), html.EscapeString(value))
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	setDevNoStore(w)
	w.WriteHeader(http.StatusConflict)
	fmt.Fprintf(w, "<!DOCTYPE html><html><body><p>%s</p>", html.EscapeString(err.Error()))
	if typed.Len() != 0 {
		fmt.Fprintf(w, "<details><summary>Show what you entered</summary><dl>%s</dl></details>", typed.String())
	}
	fmt.Fprint(w, "</body></html>")
}
