package visualforce

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"weak"

	"github.com/glade-sh/glade/internal/project"
)

// A project's browser requests and VMs share its last compiled definitions.
var (
	pageRegistryMu sync.RWMutex
	acceptedPages  = make(map[string]*rootPages)
)

type rootPages struct {
	snapshotMu       sync.Mutex
	pages            map[string]registeredPage
	owners           map[weak.Pointer[string]]bool
	loadSequence     uint64
	lastRegistration uint64
	rejections       rejectionRecord
}

type registeredPage struct {
	page     Page
	sequence uint64
}

type pagePublication struct {
	registry *rootPages
	sequence uint64
}

// bindPageRegistry runs under pageRegistryMu. A loaded project's package
// directory slice is shared by its copies (including VM render environments).
// Minimal projects built directly by callers have only the page inventory.
func bindPageRegistry(p project.Project, root string, create bool) *rootPages {
	if len(p.VisualforcePageFiles) == 0 {
		return nil
	}
	owner := &p.VisualforcePageFiles[0]
	if len(p.PackageDirectories) != 0 {
		owner = &p.PackageDirectories[0].Path
	}
	ref := weak.Make(owner)
	entry := acceptedPages[root]
	if entry != nil {
		if entry.owners[ref] {
			return entry
		}
		// A new load can arrive before the last owner's cleanup runs.
		for previous := range entry.owners {
			if previous.Value() == nil {
				delete(entry.owners, previous)
			}
		}
		if len(entry.owners) == 0 {
			delete(acceptedPages, root)
			entry = nil
		}
	}
	if entry == nil {
		if !create {
			return nil
		}
		entry = &rootPages{owners: make(map[weak.Pointer[string]]bool)}
		acceptedPages[root] = entry
	}
	entry.owners[ref] = true
	runtime.AddCleanup(owner, func(dead weak.Pointer[string]) {
		pageRegistryMu.Lock()
		defer pageRegistryMu.Unlock()
		if current := acceptedPages[root]; current != nil {
			delete(current.owners, dead)
			if len(current.owners) == 0 {
				delete(acceptedPages, root)
			}
		}
	}, ref)
	return entry
}

// Serialize source capture for one root so the sequence orders the snapshots
// that loaders actually read. Runtime rendering proceeds outside this lock.
func beginPagePublication(p project.Project) pagePublication {
	// Snapshot-backed loads read pinned source independently of the live registry.
	if p.Root == "" || p.Inputs() != nil {
		return pagePublication{}
	}
	root := filepath.Clean(p.Root)
	pageRegistryMu.Lock()
	entry := acceptedPages[root]
	if len(p.VisualforcePageFiles) != 0 {
		entry = bindPageRegistry(p, root, true)
	}
	pageRegistryMu.Unlock()
	if entry == nil {
		return pagePublication{}
	}
	entry.snapshotMu.Lock()
	entry.loadSequence++
	return pagePublication{registry: entry, sequence: entry.loadSequence}
}

func (load pagePublication) finishSnapshot() {
	if load.registry != nil {
		load.registry.snapshotMu.Unlock()
	}
}

// A registration reconciles the full declaration set. A render only
// publishes the pages it read.
func (load pagePublication) publish(pages []Page, registration *project.Project) {
	entry := load.registry
	if entry == nil {
		return
	}
	pageRegistryMu.Lock()
	defer pageRegistryMu.Unlock()
	if registration != nil {
		if entry.lastRegistration > load.sequence {
			return
		}
		next := make(map[string]registeredPage, len(registration.VisualforcePageFiles))
		for _, file := range registration.VisualforcePageFiles {
			key := lookupKey(nameFromPath(file, ".page"))
			if previous, ok := entry.pages[key]; ok {
				next[key] = previous
			}
		}
		// Rendering can finish between capture and a deferred registration.
		for key, previous := range entry.pages {
			if previous.sequence > load.sequence {
				next[key] = previous
			}
		}
		entry.pages = next
		entry.lastRegistration = load.sequence
		// A strict load can register pages without recording diagnostics.
		if entry.rejections.sequence < load.sequence {
			entry.rejections = rejectionRecord{sequence: load.sequence}
		}
	} else if entry.pages == nil {
		entry.pages = make(map[string]registeredPage)
	}
	for _, page := range pages {
		if page.markup == "" || page.retained {
			continue
		}
		key := lookupKey(page.Name)
		previous, exists := entry.pages[key]
		if previous.sequence > load.sequence || !exists && entry.lastRegistration > load.sequence {
			continue
		}
		entry.pages[key] = registeredPage{page: page, sequence: load.sequence}
	}
}

type rejectedPageUpdate struct{ error }

func (e rejectedPageUpdate) Unwrap() error { return e.error }

type mismatchedEndTagError string

func (e mismatchedEndTagError) Error() string { return string(e) }

func isMismatchedEndTag(err error) bool {
	var mismatch mismatchedEndTagError
	return errors.As(err, &mismatch)
}

func pageSourceCanRetain(rejection error) bool {
	var reference rejectedPageUpdate
	return isProcessingInstructionError(rejection) || errors.As(rejection, &reference)
}

func previouslyAcceptedPage(p project.Project, page Page, rejection error) (Page, bool) {
	var gate pageAPIFeatureError
	if p.Root == "" || p.Inputs() != nil || !(errors.As(rejection, &gate) || pageSourceCanRetain(rejection)) {
		return Page{}, false
	}
	pageRegistryMu.Lock()
	defer pageRegistryMu.Unlock()
	entry := bindPageRegistry(p, filepath.Clean(p.Root), false)
	if entry == nil {
		return Page{}, false
	}
	accepted := entry.pages[lookupKey(page.Name)].page
	if accepted.markup == "" {
		return Page{}, false
	}
	accepted.retained = true
	accepted.File = page.File
	return accepted, true
}

// HasAcceptedPageForFiles reports whether a live project owner can still
// supply an accepted definition for any of these rejected page files.
func HasAcceptedPageForFiles(root string, files []string) bool {
	pageRegistryMu.RLock()
	defer pageRegistryMu.RUnlock()
	entry := acceptedPages[filepath.Clean(root)]
	if entry == nil {
		return false
	}
	for owner := range entry.owners {
		if owner.Value() == nil {
			continue
		}
		for _, file := range files {
			if entry.pages[lookupKey(nameFromPath(file, ".page"))].page.markup != "" {
				return true
			}
		}
		return false
	}
	return false
}

// ReadMarkup returns the same source that supplied the compiled metadata.
// Pages loaded for live preview read their current source.
func (page Page) ReadMarkup() (string, error) {
	if page.markup != "" {
		return page.markup, nil
	}
	data, err := os.ReadFile(page.File)
	return string(data), err
}
