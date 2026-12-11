package visualforce

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// rejectionRecord holds the files left out by PageNamesWithDiagnostics for
// one project root when the result is independent of retained definitions.
// It is reused while the source API version, declared namespaces and file stamps match.
//
// The signature excludes Apex files, so it cannot order two loads. The
// publication that produced the record does: a deferred write from an older
// load must not replace a newer load's result. A record with reusable unset
// only keeps that order after a newer load left nothing to reuse.
type rejectionRecord struct {
	signature string
	rejected  []PageRejection
	sequence  uint64
	reusable  bool
}

func pageInputsSignature(p project.Project) string {
	if p.Root == "" || p.Inputs() != nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%q#%q#", p.SourceAPIVersion, pageQualifierNamespaces(p))
	addFile := func(path string) {
		info, err := os.Stat(path)
		if err != nil {
			fmt.Fprintf(&b, "%s|missing;", path)
			return
		}
		fmt.Fprintf(&b, "%s|%d|%d;", path, info.Size(), info.ModTime().UnixNano())
	}
	for _, group := range [][]string{p.VisualforcePageFiles, p.VisualforceComponentFiles} {
		for _, path := range group {
			addFile(path)
			if sidecar := visualforceMetadataPath(path); sidecar != path {
				addFile(sidecar)
			}
		}
		b.WriteString("#")
	}
	for _, group := range [][]string{p.ProfileFiles, p.PermissionSetFiles, p.PermissionSetGroupFiles} {
		for _, path := range group {
			addFile(path)
		}
		b.WriteString("#")
	}
	return b.String()
}

func (publication pagePublication) recordRejections(signature string, rejected []PageRejection) {
	entry := publication.registry
	pageRegistryMu.Lock()
	defer pageRegistryMu.Unlock()
	if entry.rejections.sequence > publication.sequence {
		return
	}
	record := rejectionRecord{sequence: publication.sequence}
	// The same rejected source can leave different includes unavailable
	// when a later render publishes a definition or its last owner is evicted.
	if !slices.ContainsFunc(rejected, PageRejection.RegistryDependent) {
		record.signature, record.rejected, record.reusable = signature, append([]PageRejection(nil), rejected...), true
	}
	entry.rejections = record
}

// PageRejections returns the pages, components and metadata files that page
// registration leaves out for p. If a previous registration's diagnostics
// depend only on unchanged source inputs, reuse them. Otherwise load again.
func PageRejections(p project.Project) []PageRejection {
	if len(p.VisualforcePageFiles) == 0 {
		return nil
	}
	if p.Root != "" && p.Inputs() == nil {
		var record rejectionRecord
		pageRegistryMu.Lock()
		if entry := bindPageRegistry(p, filepath.Clean(p.Root), false); entry != nil {
			record = entry.rejections
		}
		pageRegistryMu.Unlock()
		if record.reusable && record.signature == pageInputsSignature(p) {
			return append([]PageRejection(nil), record.rejected...)
		}
	}
	_, rejected := PageNamesWithDiagnostics(p, nil)
	return rejected
}

// PageRejectionMessages formats the rejections of p and of its loaded
// dependencies as one line per file: "visualforce: <file>: <message>". Files
// are relative to root when they sit under it.
func PageRejectionMessages(root string, p project.Project) []string {
	var messages []string
	seen := map[string]bool{}
	var visit func(project.Project)
	visit = func(p project.Project) {
		for _, rejection := range PageRejections(p) {
			file := rejection.File
			if root != "" && file != "" {
				if rel, err := filepath.Rel(root, file); err == nil && !strings.HasPrefix(rel, "..") {
					file = rel
				}
			}
			message := strings.Join(strings.Fields(rejection.Message), " ")
			line := "visualforce: " + file + ": " + message
			if file == "" {
				line = "visualforce: " + message
			}
			if !seen[line] {
				seen[line] = true
				messages = append(messages, line)
			}
		}
		for _, dep := range p.ManagedPackageDependencies {
			if dep.Status == "loaded" && dep.Project != nil {
				visit(*dep.Project)
			}
		}
	}
	visit(p)
	return messages
}
