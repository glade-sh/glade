package visualforce

import (
	"errors"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// loadCache memoizes the project-wide work of one strict load sequence: the
// Apex declaration scan behind expression validation, the controller compile
// gate, the component and alternative-rendering project checks, and the parsed
// page and component index. The per-page fallback in pageNames loads the same
// project once per page; without the cache every load parsed every Apex file
// again (and compiled the project when no ControllerCompilation matched), so a
// project with one bad page paid pages x classes. Entries are keyed by the
// inputs they depend on, so a load with a different file set recomputes.
//
// A cache belongs to one call chain and is never shared across goroutines.
type loadCache struct {
	retained   map[string]Page // Definitions retained during registration against the full declaration set.
	sources    memo[*expressionValidationSources]
	components memo[struct{}]
	alternates memo[struct{}]
	parsed     memo[parsedIndex]
	rejected   memo[map[string]bool]
	objects    memo[[]string]
}

type memo[T any] struct {
	done  bool
	key   string
	value T
	err   error
}

func (m *memo[T]) get(key string, compute func() (T, error)) (T, error) {
	if !m.done || m.key != key {
		m.value, m.err = compute()
		m.key = key
		m.done = true
	}
	return m.value, m.err
}

type parsedIndex struct {
	pages         []Page
	components    []Component
	retainedFiles map[string]bool
	rejectedPages map[string]Page
}

// apexSourceParses counts Apex files parsed for expression validation and
// controller compiles run by the controller gate. Tests use them to prove that
// registering N pages over M classes parses each class once.
// standardControllerSchemaLoads counts reads of the project's object metadata
// for pages with a custom standard controller.
var (
	apexSourceParses              atomic.Uint64
	controllerCompiles            atomic.Uint64
	standardControllerSchemaLoads atomic.Uint64
)

// ControllerProjectCompiles reports how often this process compiled a whole
// project to find the controllers its pages may not use. It is a diagnostic
// for route tests.
func ControllerProjectCompiles() uint64 { return controllerCompiles.Load() }

func apexFilesKey(p project.Project) string {
	return strings.Join(p.ApexFiles, "\x00")
}

func pageFilesKey(p project.Project) string {
	return strings.Join(p.VisualforcePageFiles, "\x00") + "\x01" + strings.Join(p.VisualforceComponentFiles, "\x00")
}

func pageAndEmailFilesKey(p project.Project) string {
	return pageFilesKey(p) + "\x01" + strings.Join(p.EmailTemplateFiles, "\x00")
}

// expressionSources returns the Apex declarations, resource registry and
// schema that expression validation reads, computed once per project source set.
func (c *loadCache) expressionSources(p project.Project) (*expressionValidationSources, error) {
	if c == nil {
		return sharedExpressionSources(p)
	}
	return c.sources.get(apexFilesKey(p)+"\x01"+p.Root+"\x01"+p.Namespace, func() (*expressionValidationSources, error) {
		return sharedExpressionSources(p)
	})
}

// objectNames returns the names of the project's objects. The loads of one
// sequence differ only in their page files, so the object files identify them.
func (c *loadCache) objectNames(p project.Project) ([]string, error) {
	if c == nil {
		return loadObjectNames(p)
	}
	return c.objects.get(strings.Join(p.ObjectFiles, "\x00")+"\x01"+p.Root, func() ([]string, error) {
		return loadObjectNames(p)
	})
}

func loadObjectNames(p project.Project) ([]string, error) {
	standardControllerSchemaLoads.Add(1)
	objects, err := schema.LoadProject(p)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(objects.Objects))
	for i, object := range objects.Objects {
		names[i] = object.Name
	}
	return names, nil
}

func (c *loadCache) rejectedControllers(p project.Project, compilation *ControllerCompilation) (map[string]bool, error) {
	if c == nil {
		return rejectedVisualforceControllersWith(p, compilation)
	}
	return c.rejected.get(apexFilesKey(p)+"\x01"+p.Root, func() (map[string]bool, error) {
		return rejectedVisualforceControllersWith(p, compilation)
	})
}

func (c *loadCache) customComponentProject(p project.Project, renderingPage bool) error {
	if c == nil || renderingPage {
		return validateCustomComponentProjectWith(p, c, renderingPage)
	}
	_, err := c.components.get(pageFilesKey(p)+"\x01"+apexFilesKey(p), func() (struct{}, error) {
		return struct{}{}, validateCustomComponentProjectWith(p, c, false)
	})
	return err
}

func (c *loadCache) alternativeRenderingProject(p project.Project) error {
	if c == nil {
		return validateAlternativeRenderingProject(p)
	}
	_, err := c.alternates.get(pageAndEmailFilesKey(p), func() (struct{}, error) {
		return struct{}{}, validateAlternativeRenderingProject(p)
	})
	return err
}

// strictIndex parses every page and component of p with structure validation.
// The parsed slices are shared between loads of the same file set; callers
// copy them into a fresh Index before building lookups.
func (c *loadCache) strictIndex(p project.Project, fallbackAPIVersion string, renderPage *string) (parsedIndex, error) {
	if c == nil || renderPage != nil {
		return parseStrictIndex(p, fallbackAPIVersion, renderPage, renderPage != nil, nil)
	}
	return c.parsed.get(pageFilesKey(p)+"\x01"+fallbackAPIVersion, func() (parsedIndex, error) {
		return parseStrictIndex(p, fallbackAPIVersion, nil, true, c.retained)
	})
}

// rejectedRenderPageError identifies a registration failure for the requested
// page while preserving its diagnostic for the compiler and preview.
type rejectedRenderPageError struct{ error }

func (e rejectedRenderPageError) Unwrap() error { return e.error }

func parseStrictIndex(p project.Project, fallbackAPIVersion string, renderPage *string, useAccepted bool, retained map[string]Page) (parsedIndex, error) {
	var parsed parsedIndex
	var target string
	var rejectedTarget, pageErr error
	if renderPage != nil && *renderPage != "" {
		target = lookupKey(pageLookupName(*renderPage))
		if !slices.ContainsFunc(p.VisualforcePageFiles, func(path string) bool {
			return lookupKey(nameFromPath(path, ".page")) == target
		}) {
			target = lookupKey(stripPageNamespace(target))
		}
	}
	for _, path := range p.VisualforcePageFiles {
		page, ok := retained[path]
		var err error
		if !ok {
			page, err = parsePageFile(path, fallbackAPIVersion, p)
			if err != nil && useAccepted {
				if accepted, ok := previouslyAcceptedPage(p, page, err); ok {
					page, err = accepted, nil
				}
			}
		}
		if page.retained {
			if parsed.retainedFiles == nil {
				parsed.retainedFiles = make(map[string]bool)
			}
			parsed.retainedFiles[path] = true
		}
		if err != nil {
			var featureErr pageAPIFeatureError
			if renderPage != nil && (errors.As(err, &featureErr) || target != "" && pageSourceCanRetain(err) && !isMismatchedEndTag(err)) {
				if rejectedTarget == nil && lookupKey(nameFromPath(path, ".page")) == target {
					rejectedTarget = err
				}
				// Keep rejected declarations for reporting include failures and
				// validating references in unrelated siblings.
				if parsed.rejectedPages == nil {
					parsed.rejectedPages = make(map[string]Page)
				}
				parsed.rejectedPages[path] = page
				continue
			}
			pageErr = err
			break
		}
		parsed.pages = append(parsed.pages, page)
	}
	if rejectedTarget != nil && !slices.ContainsFunc(parsed.pages, func(page Page) bool { return lookupKey(page.Name) == target }) {
		return parsedIndex{}, rejectedRenderPageError{rejectedTarget}
	}
	if pageErr != nil {
		return parsedIndex{}, pageErr
	}
	for _, path := range p.VisualforceComponentFiles {
		component, err := parseComponentFile(path, fallbackAPIVersion, p)
		if err != nil {
			return parsedIndex{}, err
		}
		parsed.components = append(parsed.components, component)
	}
	return parsed, nil
}
