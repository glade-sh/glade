package testreport

import (
	"fmt"
	"html"
	"io"
	"path/filepath"
	"strings"
)

// NotRunSource is a project file that Glade left out of the run, whole or in
// part, because of a limit of its own. Salesforce runs the file, so a test
// that relies on it says nothing here. It does not fail the run; a class or a
// trigger that does not compile is a CompileExclusion and does.
type NotRunSource struct {
	// Kind is class, trigger, flow, workflow or metadata.
	Kind     string          `json:"kind"`
	Name     string          `json:"name"`
	File     string          `json:"file"`
	Problems []NotRunProblem `json:"problems"`
}

// NotRunProblem is one reason why Glade left a file out. Code and Message are
// those of glade check.
type NotRunProblem struct {
	Code    string `json:"code,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

// NotRunSourceFor names the source file of a diagnostic.
func NotRunSourceFor(file string) NotRunSource {
	source := NotRunSource{Kind: "metadata", Name: strings.TrimSuffix(filepath.Base(file), "-meta.xml"), File: file}
	for _, kind := range []struct{ suffix, name string }{
		{".cls", "class"}, {".trigger", "trigger"}, {".flow", "flow"}, {".workflow", "workflow"},
	} {
		if name, ok := strings.CutSuffix(source.Name, kind.suffix); ok {
			source.Kind, source.Name = kind.name, name
			break
		}
	}
	return source
}

func (source NotRunSource) detail() string {
	details := make([]string, 0, len(source.Problems))
	for _, problem := range source.Problems {
		detail := strings.Join(strings.Fields(problem.Message), " ")
		if problem.Line > 0 {
			detail = fmt.Sprintf("line %d: %s", problem.Line, detail)
		}
		details = append(details, detail)
	}
	return strings.Join(details, "; ")
}

// writeConsoleNotRun writes one line for each file.
func writeConsoleNotRun(out *strings.Builder, sources []NotRunSource) {
	if len(sources) == 0 {
		return
	}
	noun := "files"
	if len(sources) == 1 {
		noun = "file"
	}
	fmt.Fprintf(out, "\nGlade did not fully run %d %s:\n", len(sources), noun)
	for _, source := range sources {
		fmt.Fprintf(out, "  %s %s (%s): %s\n", source.Kind, source.Name, filepath.Base(source.File), source.detail())
	}
}

func writeNotRunAnnotations(w io.Writer, sources []NotRunSource) error {
	for _, source := range sources {
		for _, problem := range source.Problems {
			props := "file=" + escapeGitHubAnnotationProperty(source.File)
			if problem.Line > 0 {
				props += fmt.Sprintf(",line=%d", problem.Line)
			}
			props += ",title=" + escapeGitHubAnnotationProperty("Not run by Glade: "+source.Kind+" "+source.Name)
			if _, err := fmt.Fprintf(w, "::warning %s::%s\n", props, escapeGitHubAnnotationData(problem.Message)); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeHTMLNotRun(w io.Writer, sources []NotRunSource) error {
	if len(sources) == 0 {
		return nil
	}
	if _, err := io.WriteString(w, "<h2>Not run by Glade</h2><table class=\"not-run\"><thead><tr><th>Kind</th><th>Name</th><th>File</th><th>Reason</th></tr></thead><tbody>\n"); err != nil {
		return err
	}
	for _, source := range sources {
		if _, err := fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			html.EscapeString(source.Kind), html.EscapeString(source.Name), html.EscapeString(source.File), html.EscapeString(source.detail())); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "</tbody></table>\n")
	return err
}
