package visualforce

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
)

type Index struct {
	Pages      []Page      `json:"pages,omitempty"`
	Components []Component `json:"components,omitempty"`

	pagesByName          map[string]int
	publication          pagePublication
	renderedPages        map[string]Page
	rejectedIncludes     map[string]Page
	registrationIncludes []registrationInclude
	pagesByFile          map[string]int
	componentsByName     map[string]int
	componentsByFile     map[string]int
}

type Page struct {
	confirmationTokenRequired bool
	markup                    string
	retained                  bool
	Name                      string           `json:"name"`
	File                      string           `json:"file,omitempty"`
	APIVersion                string           `json:"apiVersion,omitempty"`
	Controller                string           `json:"controller,omitempty"`
	StandardController        string           `json:"standardController,omitempty"`
	RecordSetVar              string           `json:"recordSetVar,omitempty"`
	Extensions                []string         `json:"extensions,omitempty"`
	Action                    string           `json:"action,omitempty"`
	ComponentAttributes       []Attribute      `json:"componentAttributes,omitempty"`
	MergeReferences           []MergeReference `json:"mergeReferences,omitempty"`
}

type Component struct {
	Name            string           `json:"name"`
	File            string           `json:"file,omitempty"`
	APIVersion      string           `json:"apiVersion,omitempty"`
	Controller      string           `json:"controller,omitempty"`
	Extensions      []string         `json:"extensions,omitempty"`
	Attributes      []Attribute      `json:"attributes,omitempty"`
	MergeReferences []MergeReference `json:"mergeReferences,omitempty"`
}

type Attribute struct {
	Name            string           `json:"name"`
	Type            string           `json:"type,omitempty"`
	AssignTo        string           `json:"assignTo,omitempty"`
	Required        string           `json:"required,omitempty"`
	Default         string           `json:"default,omitempty"`
	Description     string           `json:"description,omitempty"`
	MergeReferences []MergeReference `json:"mergeReferences,omitempty"`
}

type MergeReference struct {
	Kind       string `json:"kind"`
	Expression string `json:"expression"`
	Root       string `json:"root,omitempty"`
	Name       string `json:"name,omitempty"`
}

// PageRejection names a page or component that the strict loader refused and
// the reason. PageNames keeps every other page; callers report these so a bad
// source file is visible without hiding unrelated Page.X references.
type PageRejection struct {
	File    string
	Message string
	// Retained reports that registration used an earlier accepted definition.
	Retained bool
	// A later publication could supply a definition for this failed update.
	missingAcceptedPage bool
}

// RegistryDependent reports whether a failed page update could use an earlier
// accepted definition, including when one is currently missing.
func (rejection PageRejection) RegistryDependent() bool {
	return rejection.Retained || rejection.missingAcceptedPage
}

// PageNames returns the sorted names that LoadProject registers for the pages
// that load. One page that fails to parse or validate is left out; its siblings
// stay registered. Metadata no page owns (permission set and profile page and
// class entries) never hides a page. Use PageNamesWithDiagnostics for the
// rejected files.
func PageNames(p project.Project) []string {
	names, _ := PageNamesWithDiagnostics(p, nil)
	return names
}

// DeclaredPageNames returns the page names a project's source declares,
// whether or not the page validates locally. An installed dependency's pages
// exist in the org that packaged them; a local validation failure there
// (for example a missing symbol in the dependency's own source) does not make
// Page.ns__Name unknown to a consumer.
func DeclaredPageNames(p project.Project) []string {
	var names []string
	seen := map[string]bool{}
	for _, path := range p.VisualforcePageFiles {
		name := nameFromPath(path, ".page")
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// PageNamesWithControllerCompilation is PageNames for a caller that already
// compiled the project's Apex. The strict loader's controller compile gate
// reuses that compilation when its index matches p; otherwise it compiles.
func PageNamesWithControllerCompilation(p project.Project, compilation *ControllerCompilation) []string {
	names, _ := PageNamesWithDiagnostics(p, compilation)
	return names
}

// PageNamesWithDiagnostics is PageNamesWithControllerCompilation plus the
// files the loader left out. A nil compilation makes the loader compile.
func PageNamesWithDiagnostics(p project.Project, compilation *ControllerCompilation) ([]string, []PageRejection) {
	return PageNamesWithDeferredPublication(p, compilation, nil)
}

// PageNamesWithDeferredPublication hands registry updates to the caller, which
// can commit them after its source generation has been accepted. A nil
// publisher applies the updates synchronously.
func PageNamesWithDeferredPublication(p project.Project, compilation *ControllerCompilation, publish func(func())) ([]string, []PageRejection) {
	signature := pageInputsSignature(p)
	cache := &loadCache{}
	names, rejected, publication := cache.sequencedPageNames(p, func(p project.Project, projectMetadata bool, only map[string]bool, rejectedIncludes map[string]Page) (Index, error) {
		return loadProjectWithControllerCompilation(p, false, true, projectMetadata, compilation, only, cache, nil, rejectedIncludes)
	}, publish)
	if signature != "" && publication.registry != nil {
		if publish == nil {
			publication.recordRejections(signature, rejected)
		} else {
			publish(func() { publication.recordRejections(signature, rejected) })
		}
	}
	return names, rejected
}

// pageLoader is the strict loader. projectMetadata false skips the checks that
// belong to no page (permission set and profile entries).
type pageLoader func(p project.Project, projectMetadata bool, only map[string]bool, rejectedIncludes map[string]Page) (Index, error)

func pageNames(p project.Project, load pageLoader, publish func(func())) ([]string, []PageRejection) {
	names, rejected, _ := (&loadCache{}).sequencedPageNames(p, load, publish)
	return names, rejected
}

// sequencedPageNames also returns the publication whose sequence orders this
// load's results against other loads of the same root.
func (cache *loadCache) sequencedPageNames(p project.Project, load pageLoader, publish func(func())) ([]string, []PageRejection, pagePublication) {
	publication := beginPagePublication(p)
	pages, rejected := func() ([]Page, []PageRejection) {
		defer publication.finishSnapshot()
		pages, rejected := cache.loadAcceptedPages(p, load)
		if publish == nil {
			publication.publish(pages, &p)
		}
		return pages, rejected
	}()
	if publish != nil && publication.registry != nil {
		publish(func() {
			publication.registry.snapshotMu.Lock()
			defer publication.registry.snapshotMu.Unlock()
			publication.publish(pages, &p)
		})
	}
	var names []string
	for _, page := range pages {
		names = append(names, page.Name)
	}
	sort.Strings(names)
	return names, rejected, publication
}

func (cache *loadCache) loadAcceptedPages(p project.Project, load pageLoader) ([]Page, []PageRejection) {
	if len(p.VisualforcePageFiles) == 0 {
		return nil, nil
	}
	fallbackAPIVersion, err := apexversion.PreserveSource(p.SourceAPIVersion)
	if err != nil {
		return nil, nil
	}
	var rejected []PageRejection
	// Registration can omit a rejected declaration while keeping a valid namesake.
	// Other parse failures exclude the entire page or component.
	badPages := map[string]bool{}
	badFiles := map[string]bool{}
	rejectedIncludes := map[string]Page{}
	for _, path := range p.VisualforcePageFiles {
		if page, err := parsePageFile(path, fallbackAPIVersion, p); err != nil {
			accepted, retained := previouslyAcceptedPage(p, page, err)
			rejected = append(rejected, PageRejection{File: path, Message: err.Error(), Retained: retained})
			if retained {
				if cache.retained == nil {
					cache.retained = make(map[string]Page)
				}
				cache.retained[path] = accepted
				continue
			}
			var featureErr pageAPIFeatureError
			if errors.As(err, &featureErr) || pageSourceCanRetain(err) {
				rejected[len(rejected)-1].missingAcceptedPage = p.Root != "" && p.Inputs() == nil
				if !isMismatchedEndTag(err) {
					badFiles[path] = true
					rejectedIncludes[lookupKey(page.Name)] = page
					continue
				}
			}
			badPages[strings.ToLower(nameFromPath(path, ".page"))] = true
		}
	}
	badComponents := map[string]bool{}
	for _, path := range p.VisualforceComponentFiles {
		if _, err := parseComponentFile(path, fallbackAPIVersion, p); err != nil {
			badComponents[strings.ToLower(nameFromPath(path, ".component"))] = true
			rejected = append(rejected, PageRejection{File: path, Message: err.Error()})
		}
	}
	live := p
	live.VisualforcePageFiles = nil
	live.VisualforceComponentFiles = nil
	for _, path := range p.VisualforcePageFiles {
		key := strings.ToLower(nameFromPath(path, ".page"))
		if !badPages[key] && !badFiles[path] {
			live.VisualforcePageFiles = append(live.VisualforcePageFiles, path)
			delete(rejectedIncludes, lookupKey(key))
		}
	}
	for _, path := range p.VisualforceComponentFiles {
		if !badComponents[strings.ToLower(nameFromPath(path, ".component"))] {
			live.VisualforceComponentFiles = append(live.VisualforceComponentFiles, path)
		}
	}
	if len(live.VisualforcePageFiles) == 0 {
		return nil, rejected
	}
	idx, err := load(live, true, nil, rejectedIncludes)
	if err == nil {
		return idx.Pages, rejected
	}
	// Metadata no page owns (permission set and profile page and class entries)
	// is still an error for LoadProject, and callers see it here, but a page
	// does not disappear because a permission set names something else.
	var access *VisualforceAccessMetadataError
	if errors.As(err, &access) {
		rejected = append(rejected, PageRejection{File: access.File, Message: access.Message})
	}
	// Component validation reports each failing component and page by file.
	// Drop those files and load again; a page that uses a failed component is
	// among them.
	var projectErr error
	for {
		var idx Index
		idx, projectErr = load(live, false, nil, rejectedIncludes)
		if projectErr == nil {
			return idx.Pages, rejected
		}
		var components *ComponentValidationError
		if !errors.As(projectErr, &components) {
			break
		}
		drop := map[string]bool{}
		for _, diagnostic := range components.Diagnostics {
			drop[diagnostic.File] = true
			rejected = append(rejected, PageRejection{File: diagnostic.File, Message: diagnostic.Message})
		}
		before := len(live.VisualforcePageFiles) + len(live.VisualforceComponentFiles)
		live.VisualforcePageFiles = slices.DeleteFunc(slices.Clone(live.VisualforcePageFiles), func(path string) bool { return drop[path] })
		live.VisualforceComponentFiles = slices.DeleteFunc(slices.Clone(live.VisualforceComponentFiles), func(path string) bool { return drop[path] })
		if len(live.VisualforcePageFiles) == 0 {
			return nil, rejected
		}
		if len(live.VisualforcePageFiles)+len(live.VisualforceComponentFiles) == before {
			break
		}
	}
	// A page-owned failure: keep each page that loads on its own.
	groups := map[string][]string{}
	var order []string
	for _, path := range live.VisualforcePageFiles {
		key := strings.ToLower(nameFromPath(path, ".page"))
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], path)
	}
	acceptedByGroup := make(map[string][]Page, len(order))
	includesByPage := map[string][]registrationInclude{}
	parentsByTarget := map[string][]int{}
	var unavailable []string
	rejectIncludeTarget := func(name, file string) (string, bool) {
		key := lookupKey(name)
		_, alreadyMissing := rejectedIncludes[key]
		rejectedIncludes[key] = Page{Name: name, File: file}
		return key, !alreadyMissing
	}
	for ordinal, key := range order {
		own := map[string]bool{}
		for _, path := range groups[key] {
			own[path] = true
		}
		file := groups[key][0]
		name := nameFromPath(file, ".page")
		idx, err := load(live, false, own, rejectedIncludes)
		if err != nil {
			rejected = append(rejected, PageRejection{File: file, Message: err.Error()})
			var includeErr registrationIncludeError
			if errors.As(err, &includeErr) {
				if target, newlyMissing := rejectIncludeTarget(name, file); newlyMissing {
					unavailable = append(unavailable, target)
				}
			}
			continue
		}
		for _, page := range idx.Pages {
			if strings.EqualFold(page.Name, name) {
				acceptedByGroup[key] = append(acceptedByGroup[key], page)
			}
		}
		if len(idx.registrationIncludes) != 0 {
			includesByPage[key] = idx.registrationIncludes
			for _, include := range idx.registrationIncludes {
				parentsByTarget[include.target] = append(parentsByTarget[include.target], ordinal)
			}
		}
	}

	// Visit only dependents of new failures, in the order the original
	// registration passes would have encountered them. A visit's position
	// encodes its pass and declaration ordinal. Each parent is queued once.
	pageCount := len(order)
	var pending []int // Descending visit positions, with the next visit last.
	queued := make([]bool, pageCount)
	scheduleParents := func(target string, after int) {
		for _, parent := range parentsByTarget[target] {
			if queued[parent] {
				continue
			}
			queued[parent] = true
			position := after - after%pageCount + parent
			if position <= after {
				position += pageCount
			}
			slot := sort.Search(len(pending), func(i int) bool { return pending[i] <= position })
			pending = slices.Insert(pending, slot, position)
		}
	}
	for _, target := range unavailable {
		scheduleParents(target, pageCount-1)
	}
	for len(pending) > 0 {
		position := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		parent := order[position%pageCount]
		for _, include := range includesByPage[parent] {
			target, missing := rejectedIncludes[include.target]
			if !missing {
				continue
			}
			file := groups[parent][0]
			if key, newlyMissing := rejectIncludeTarget(nameFromPath(file, ".page"), file); newlyMissing {
				scheduleParents(key, position)
			}
			rejected = append(rejected, PageRejection{File: file, Message: include.rejection(target).Error()})
			delete(acceptedByGroup, parent)
			break
		}
	}
	var accepted []Page
	for _, key := range order {
		accepted = append(accepted, acceptedByGroup[key]...)
	}
	return accepted, rejected
}

func LoadProject(p project.Project) (Index, error) {
	publication := beginPagePublication(p)
	defer publication.finishSnapshot()
	idx, err := loadProject(p, false, true)
	if err == nil {
		publication.publish(idx.Pages, &p)
	}
	return idx, err
}

// LoadProjectForRender validates page and component metadata and markup while
// leaving expressions and deployment reference checks to their respective paths.
// Preview requests must locate the page and authorize the principal before
// displaying expression diagnostics; hosted components retain their runtime
// unsupported boundary even when their deployment dependencies are unavailable.
func LoadProjectForRender(p project.Project) (Index, error) {
	return LoadProjectForPageRender(p, "", false)
}

// LoadProjectForPageRender excludes siblings rejected by an API requirement
// or a processing instruction from the requested page's render index.
// Preview uses expression validation after authorization.
func LoadProjectForPageRender(p project.Project, pageName string, validateExpressions bool) (Index, error) {
	return renderLoad{name: pageName, snapshotMarkup: validateExpressions && pageName != ""}.load(p, validateExpressions)
}

type renderLoad struct {
	name           string
	snapshotMarkup bool
}

func (r renderLoad) load(p project.Project, validateExpressions bool) (Index, error) {
	return loadProjectWithControllerCompilation(p, false, validateExpressions, true, nil, nil, nil, &r, nil)
}

func LoadProjectBestEffort(p project.Project) Index {
	idx, _ := loadProject(p, true, false)
	return idx
}

func loadProject(p project.Project, bestEffort, validateExpressions bool) (Index, error) {
	return loadProjectWithControllerCompilation(p, bestEffort, validateExpressions, true, nil, nil, nil, nil, nil)
}

// only, when non-nil, limits the per-file validation to those paths. Every file
// is still parsed and indexed, so a reference from a validated page to another
// page resolves against the whole project. cache, when non-nil, shares the
// project-wide work (Apex scan, controller compile gate, project checks, parsed
// index) between loads of the same project; a nil cache recomputes it.
func loadProjectWithControllerCompilation(p project.Project, bestEffort, validateExpressions, projectMetadata bool, compilation *ControllerCompilation, only map[string]bool, cache *loadCache, render *renderLoad, registrationRejectedIncludes map[string]Page) (Index, error) {
	idx := Index{}
	var renderPage *string
	if render != nil {
		renderPage = &render.name
		if render.snapshotMarkup {
			idx.publication = beginPagePublication(p)
			defer idx.publication.finishSnapshot()
		}
	}
	fallbackAPIVersion, err := apexversion.PreserveSource(p.SourceAPIVersion)
	if err != nil {
		if bestEffort {
			return idx, nil
		}
		return Index{}, fmt.Errorf("invalid project source API version: %w", err)
	}
	if !bestEffort && validateExpressions && projectMetadata {
		if err := ValidateVisualforceAccessMetadata(p); err != nil {
			return Index{}, err
		}
	}
	var parsed parsedIndex
	var parseErr error
	if !bestEffort {
		parsed, parseErr = cache.strictIndex(p, fallbackAPIVersion, renderPage)
		// Retained pages are already compiled. Keep them in the index and
		// keep their rejected replacements out of source validation.
		if len(parsed.retainedFiles) != 0 {
			p.VisualforcePageFiles = slices.DeleteFunc(slices.Clone(p.VisualforcePageFiles), func(path string) bool {
				return parsed.retainedFiles[path]
			})
		}
	}
	if !bestEffort && validateExpressions {
		active := p
		if len(parsed.rejectedPages) != 0 {
			active.VisualforcePageFiles = slices.DeleteFunc(slices.Clone(p.VisualforcePageFiles), func(path string) bool {
				_, rejected := parsed.rejectedPages[path]
				return rejected
			})
		}
		if len(active.VisualforceComponentFiles) != 0 {
			if err := cache.customComponentProject(active, renderPage != nil && *renderPage != ""); err != nil {
				return Index{}, err
			}
		}
		if only != nil {
			// A page-by-page load validates only its own page's alternative
			// rendering, so one page's stylesheet does not reject the others.
			if err := validateAlternativeRenderingPages(active, only); err != nil {
				return Index{}, err
			}
		} else if err := cache.alternativeRenderingProject(active); err != nil {
			return Index{}, err
		}
	}
	var rejectedPages map[string]Page
	if bestEffort {
		for _, path := range p.VisualforcePageFiles {
			page, err := parsePageFileLenient(path, fallbackAPIVersion, p)
			if err != nil {
				continue
			}
			idx.Pages = append(idx.Pages, page)
		}
		for _, path := range p.VisualforceComponentFiles {
			component, err := parseComponentFileLenient(path, fallbackAPIVersion, p)
			if err != nil {
				continue
			}
			idx.Components = append(idx.Components, component)
		}
	} else {
		if parseErr != nil {
			return Index{}, parseErr
		}
		idx.Pages = append([]Page(nil), parsed.pages...)
		idx.Components = append([]Component(nil), parsed.components...)
		rejectedPages = parsed.rejectedPages
		if len(rejectedPages) != 0 {
			idx.rejectedIncludes = make(map[string]Page, len(rejectedPages))
			for _, path := range p.VisualforcePageFiles {
				if page, ok := rejectedPages[path]; ok {
					idx.rejectedIncludes[lookupKey(page.Name)] = page
				}
			}
		}
	}
	idx.sortAndBuildLookups()
	if !bestEffort {
		var expressions *expressionValidationContext
		var rejectedControllers map[string]bool
		siblingExpressionIndex := &idx
		var requestedFile string
		if validateExpressions && len(rejectedPages) != 0 {
			requested, _ := idx.Page(*renderPage)
			requestedFile = requested.File
			// Keep declarations visible when checking siblings. A sibling's
			// link to a rejected page must not turn into a project-wide error.
			declared := idx
			declared.Pages = slices.Clone(idx.Pages)
			for _, page := range rejectedPages {
				declared.Pages = append(declared.Pages, page)
			}
			declared.sortAndBuildLookups()
			siblingExpressionIndex = &declared
		}
		var objects []string
		objectsLoaded := false
		objectNames := func() (_ []string, err error) {
			if !objectsLoaded {
				if objects, err = cache.objectNames(p); err != nil {
					return nil, err
				}
				objectsLoaded = true
			}
			return objects, nil
		}
		for _, path := range append(append([]string(nil), p.VisualforcePageFiles...), p.VisualforceComponentFiles...) {
			if strings.HasSuffix(strings.ToLower(path), ".page-meta.xml") {
				continue
			}
			if _, rejected := rejectedPages[path]; rejected || only != nil && !only[path] {
				continue
			}
			source, err := p.ReadFile(path)
			if err != nil {
				return Index{}, err
			}
			if renderPage == nil && validateExpressions || render != nil && render.snapshotMarkup {
				if i, ok := idx.pagesByFile[filepath.Clean(path)]; ok {
					idx.Pages[i].markup = string(source)
				}
			}
			sourceName := nameFromPath(path, filepath.Ext(path))
			tree, err := parseMarkupTree(string(source), sourceName)
			if err != nil {
				return Index{}, err
			}
			if err := validateMarkupComponents(tree, &idx, p.Namespace); err != nil {
				return Index{}, err
			}
			if len(registrationRejectedIncludes) != 0 && strings.HasSuffix(strings.ToLower(path), ".page") {
				var includes *[]registrationInclude
				if only != nil {
					includes = &idx.registrationIncludes
				}
				if err := validateRegistrationIncludes(tree, sourceName, registrationRejectedIncludes, includes); err != nil {
					return Index{}, err
				}
			}
			if err := validateRemoteObjectDeclarations(tree, p); err != nil {
				return Index{}, err
			}
			if err := validatePresentationControllerTypes(tree, p); err != nil {
				return Index{}, err
			}
			if root := visualforceControllerRoot(tree); validateExpressions && hasVisualforceControllerCompilationContext(p, path) && root != nil {
				if err := validateStandardControllerObject(root, p, objectNames); err != nil {
					return Index{}, err
				}
			}
			if root := visualforceControllerRoot(tree); validateExpressions && hasVisualforceControllerCompilationContext(p, path) && root != nil && (root.Attribute("controller") != "" || root.Attribute("extensions") != "") {
				if expressions == nil {
					expressions, err = newExpressionValidationContextWith(p, &idx, cache)
					if err != nil {
						return Index{}, err
					}
				}
				if rejectedControllers == nil {
					rejectedControllers, err = cache.rejectedControllers(p, compilation)
					if err != nil {
						return Index{}, err
					}
				}
				if err := validateCompiledControllerDeclarations(root, rejectedControllers); err != nil {
					return Index{}, err
				}
				if err := validateControllerDeclarations(root, expressions.classes); err != nil {
					return Index{}, err
				}
			}
			if validateExpressions && strings.Contains(string(source), "{!") {
				if expressions == nil {
					expressions, err = newExpressionValidationContextWith(p, &idx, cache)
					if err != nil {
						return Index{}, err
					}
				}
				expressions.index = &idx
				if path != requestedFile {
					expressions.index = siblingExpressionIndex
				}
				if err := expressions.validate(tree, sourceName); err != nil {
					return Index{}, err
				}
			}
			if validateExpressions && path == requestedFile {
				if err := spliceIncludedPages(tree, &idx, map[string]bool{lookupKey(*renderPage): true}); err != nil {
					return Index{}, validateRejectedIncludeExpressions(p, &idx, cache, err)
				}
			}
		}
	}
	return idx, nil
}

type registrationIncludeError string

func (e registrationIncludeError) Error() string { return string(e) }

type registrationInclude struct {
	target, source string
	line, column   int
	rooted         bool
}

func (include registrationInclude) rejection(page Page) registrationIncludeError {
	if include.rooted {
		return registrationIncludeError(fmt.Sprintf("Page %s does not exist in %s at line %d column %d", page.Name, include.source, include.line, include.column))
	}
	return registrationIncludeError(fmt.Sprintf("Unknown page %s referenced by attribute pageName in <apex:include> in %s at line %d column %d", page.Name, include.source, include.line, include.column))
}

// Cold registration can resolve literal includes only against deployed pages.
// Record dependencies during per-page fallback in case a target fails later.
func validateRegistrationIncludes(node *MarkupNode, sourceName string, rejected map[string]Page, includes *[]registrationInclude) error {
	if isApexStructureTag(node, "include") {
		name, rooted := literalIncludeName(node.Attribute("pagename"))
		include := registrationInclude{
			target: lookupKey(name), source: sourceName,
			line: node.tagEndLine, column: node.tagEndColumn, rooted: rooted,
		}
		if page, missing := rejected[include.target]; missing {
			return include.rejection(page)
		}
		if includes != nil {
			*includes = append(*includes, include)
		}
	}
	for _, child := range node.Children {
		if err := validateRegistrationIncludes(child, sourceName, rejected, includes); err != nil {
			return err
		}
	}
	return nil
}

// Preserve expression diagnostics for the rejected dependency identified by
// an explicit include. The child remains unavailable even if it validates.
func validateRejectedIncludeExpressions(p project.Project, idx *Index, cache *loadCache, includeErr error) error {
	var rejected *rejectedPageIncludeError
	if !errors.As(includeErr, &rejected) {
		return includeErr
	}
	source, err := p.ReadFile(rejected.page.File)
	if err != nil {
		return err
	}
	if !strings.Contains(string(source), "{!") {
		return includeErr
	}
	tree, err := parseMarkupTree(string(source), rejected.page.Name)
	if err != nil {
		return err
	}
	expressions, err := newExpressionValidationContextWith(p, idx, cache)
	if err != nil {
		return err
	}
	if err := expressions.validate(tree, rejected.page.Name); err != nil {
		return err
	}
	return includeErr
}

func ParsePageFile(path string) (Page, error) {
	return parsePageFile(path, "")
}

func parsePageFile(path, fallbackAPIVersion string, projects ...project.Project) (Page, error) {
	return parsePageFileWithStructureValidation(path, fallbackAPIVersion, true, projects...)
}

func parsePageFileLenient(path, fallbackAPIVersion string, projects ...project.Project) (Page, error) {
	return parsePageFileWithStructureValidation(path, fallbackAPIVersion, false, projects...)
}

func parsePageFileWithStructureValidation(path, fallbackAPIVersion string, validateStructure bool, projects ...project.Project) (Page, error) {
	page := Page{Name: nameFromPath(path, ".page"), File: path}
	metadataOnly := strings.HasSuffix(strings.ToLower(path), ".page-meta.xml")
	var root *MarkupNode
	if validateStructure && !metadataOnly {
		var err error
		root, err = validatedVisualforceRoot(path, "page", projects...)
		if err != nil {
			if isMismatchedEndTag(err) {
				api, _ := resource.EffectiveVisualforceAPIVersionForProject(inputProject(projects), path, fallbackAPIVersion)
				if api == "65.0" {
					return page, rejectedPageUpdate{err}
				}
			}
			if pageSourceCanRetain(err) {
				return page, err
			}
			return Page{}, err
		}
	}
	if validateStructure {
		if err := validateVisualforceMetadata(path, "ApexPage", &page, projects...); err != nil {
			return Page{}, err
		}
	}
	doc, err := parseMarkup(path, projects...)
	if err != nil {
		return Page{}, err
	}
	page.APIVersion, err = resource.EffectiveVisualforceAPIVersionForProject(inputProject(projects), path, fallbackAPIVersion)
	if err != nil {
		return Page{}, err
	}
	for _, token := range doc.Tokens {
		if token.Start {
			if strings.EqualFold(token.Local, "page") && page.Controller == "" && page.StandardController == "" {
				page.Controller = attr(token.Attrs, "controller")
				page.StandardController = attr(token.Attrs, "standardController")
				page.RecordSetVar = attr(token.Attrs, "recordSetVar")
				page.Extensions = splitCSV(attr(token.Attrs, "extensions"))
				page.Action = attr(token.Attrs, "action")
			}
			if strings.EqualFold(token.Local, "attribute") {
				page.ComponentAttributes = append(page.ComponentAttributes, attributeFromToken(token))
			}
			for _, value := range token.Attrs {
				page.MergeReferences = append(page.MergeReferences, ExtractMergeReferences(value)...)
			}
			continue
		}
		page.MergeReferences = append(page.MergeReferences, ExtractMergeReferences(token.Text)...)
	}
	page.MergeReferences = dedupeMergeReferences(page.MergeReferences)
	if validateStructure && !metadataOnly {
		if err := validatePageAPIFeatures(inputProject(projects), path, page.APIVersion); err != nil {
			return page, err
		}
	}
	if root != nil {
		if err := unboundPageOutput(root, page); err != nil {
			return page, err
		}
	}
	if root != nil && (apexversion.Range{Since: 65, Until: 69}).Allows(page.APIVersion) {
		if target := unresolvedRootedLocalInclude(root, inputProject(projects)); target != "" {
			return page, rejectedPageUpdate{fmt.Errorf("Page %s does not exist", target)}
		}
	}
	return page, nil
}

func ParseComponentFile(path string) (Component, error) {
	return parseComponentFile(path, "")
}

func parseComponentFile(path, fallbackAPIVersion string, projects ...project.Project) (Component, error) {
	return parseComponentFileWithStructureValidation(path, fallbackAPIVersion, true, projects...)
}

func parseComponentFileLenient(path, fallbackAPIVersion string, projects ...project.Project) (Component, error) {
	return parseComponentFileWithStructureValidation(path, fallbackAPIVersion, false, projects...)
}

func parseComponentFileWithStructureValidation(path, fallbackAPIVersion string, validateStructure bool, projects ...project.Project) (Component, error) {
	if validateStructure {
		if _, err := validatedVisualforceRoot(path, "component", projects...); err != nil {
			return Component{}, err
		}
		if err := validateVisualforceMetadata(path, "ApexComponent", nil, projects...); err != nil {
			return Component{}, err
		}
	}
	doc, err := parseMarkup(path, projects...)
	if err != nil {
		return Component{}, err
	}
	component := Component{Name: nameFromPath(path, ".component"), File: path}
	component.APIVersion, err = resource.EffectiveVisualforceAPIVersionForProject(inputProject(projects), path, fallbackAPIVersion)
	if err != nil {
		return Component{}, err
	}
	for _, token := range doc.Tokens {
		if token.Start {
			if strings.EqualFold(token.Local, "component") && component.Controller == "" {
				component.Controller = attr(token.Attrs, "controller")
				component.Extensions = splitCSV(attr(token.Attrs, "extensions"))
			}
			if strings.EqualFold(token.Local, "attribute") {
				component.Attributes = append(component.Attributes, attributeFromToken(token))
			}
			for _, value := range token.Attrs {
				component.MergeReferences = append(component.MergeReferences, ExtractMergeReferences(value)...)
			}
			continue
		}
		component.MergeReferences = append(component.MergeReferences, ExtractMergeReferences(token.Text)...)
	}
	component.MergeReferences = dedupeMergeReferences(component.MergeReferences)
	return component, nil
}

func pageLookupName(name string) string {
	name = strings.TrimSpace(name)
	if hasPrefixFold(name, "page.") {
		name = name[len("Page."):]
	}
	return name
}

func (i Index) Page(name string) (Page, bool) {
	page, ok, _ := i.lookupPage(name, false)
	return page, ok
}

type rejectedPageIncludeError struct {
	page                Page
	rejectsRegistration bool
}

func (e *rejectedPageIncludeError) Error() string {
	return fmt.Sprintf("Included page does not exist: %s", e.page.Name)
}

func literalIncludeName(name string) (string, bool) {
	return strings.CutPrefix(strings.TrimSpace(name), "/apex/")
}

func (i Index) pageForInclude(name string) (Page, bool, error) {
	if target, rooted := literalIncludeName(name); rooted {
		if page, ok, err := i.lookupPageKey(lookupKey(target), true); ok || err != nil {
			return page, ok, err
		}
		// A namespace-qualified include can render an unqualified local page.
		return i.lookupPageKey(lookupKey(stripPageNamespace(target)), false)
	}
	return i.lookupPage(name, true)
}

func (i Index) lookupPage(name string, checkRejected bool) (Page, bool, error) {
	name = pageLookupName(name)
	for _, key := range [2]string{lookupKey(name), lookupKey(stripPageNamespace(name))} {
		if page, ok, err := i.lookupPageKey(key, checkRejected); ok || err != nil {
			return page, ok, err
		}
	}
	return Page{}, false, nil
}

func (i Index) lookupPageKey(key string, checkRejected bool) (Page, bool, error) {
	if idx, ok := i.pagesByName[key]; ok {
		return i.Pages[idx], true, nil
	}
	if page, ok := i.rejectedIncludes[key]; checkRejected && ok {
		return Page{}, false, &rejectedPageIncludeError{page: page}
	}
	return Page{}, false, nil
}

func (i Index) PageReference(name string) (Page, bool) {
	return i.Page(name)
}

func (i Index) HasPageReference(name string) bool {
	_, ok := i.Page(name)
	return ok
}

func (i Index) PageFile(path string) (Page, bool) {
	idx, ok := i.pagesByFile[filepath.Clean(path)]
	if !ok {
		return Page{}, false
	}
	return i.Pages[idx], true
}

func (i Index) Component(name string) (Component, bool) {
	idx, ok := i.componentsByName[lookupKey(name)]
	if !ok {
		return Component{}, false
	}
	return i.Components[idx], true
}

func (i Index) ComponentFile(path string) (Component, bool) {
	idx, ok := i.componentsByFile[filepath.Clean(path)]
	if !ok {
		return Component{}, false
	}
	return i.Components[idx], true
}

func (i *Index) sortAndBuildLookups() {
	sort.Slice(i.Pages, func(a, b int) bool { return i.Pages[a].Name < i.Pages[b].Name })
	sort.Slice(i.Components, func(a, b int) bool { return i.Components[a].Name < i.Components[b].Name })
	i.pagesByName = make(map[string]int, len(i.Pages))
	i.pagesByFile = make(map[string]int, len(i.Pages))
	for n, page := range i.Pages {
		i.pagesByName[lookupKey(page.Name)] = n
		i.pagesByFile[filepath.Clean(page.File)] = n
	}
	i.componentsByName = make(map[string]int, len(i.Components))
	i.componentsByFile = make(map[string]int, len(i.Components))
	for n, component := range i.Components {
		i.componentsByName[lookupKey(component.Name)] = n
		i.componentsByFile[filepath.Clean(component.File)] = n
	}
}

type markupDoc struct {
	Tokens []markupToken
}

type markupToken struct {
	Start bool
	Local string
	Attrs map[string]string
	Text  string
}

func inputProject(projects []project.Project) project.Project {
	if len(projects) != 0 {
		return projects[0]
	}
	return project.Project{}
}

func parseMarkup(path string, projects ...project.Project) (markupDoc, error) {
	content, err := inputProject(projects).ReadFile(path)
	if err != nil {
		return markupDoc{}, err
	}
	doc := markupDoc{}
	source := normalizeExpressionQuotes(string(content))
	doc.Tokens = append(doc.Tokens, scanMarkupStartTokens(source)...)
	if text := strings.TrimSpace(source); text != "" {
		doc.Tokens = append(doc.Tokens, markupToken{Text: text})
	}
	if len(doc.Tokens) == 0 {
		return markupDoc{}, fmt.Errorf("no Visualforce markup found in %s", path)
	}
	return doc, nil
}

var attrRE = regexp.MustCompile(`(?s)([A-Za-z_][A-Za-z0-9_.:-]*)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

func scanMarkupStartTokens(source string) []markupToken {
	var tokens []markupToken
	for offset := 0; offset < len(source); {
		start := strings.IndexByte(source[offset:], '<')
		if start < 0 {
			break
		}
		start += offset
		var endMarker string
		switch {
		case strings.HasPrefix(source[start:], "<!--"):
			endMarker = "-->"
		case strings.HasPrefix(source[start:], "<![CDATA["):
			endMarker = "]]>"
		case strings.HasPrefix(source[start:], "<?"):
			endMarker = "?>"
		}
		if endMarker != "" {
			end := strings.Index(source[start:], endMarker)
			if end < 0 {
				break
			}
			offset = start + end + len(endMarker)
			continue
		}
		nameStart := start + 1
		for nameStart < len(source) && isMarkupWhitespace(source[nameStart]) {
			nameStart++
		}
		if nameStart >= len(source) {
			break
		}
		switch source[nameStart] {
		case '/', '!', '?':
			next := findStartTagEnd(source, nameStart+1)
			if next < 0 {
				return tokens
			}
			offset = next + 1
			continue
		}
		nameEnd := nameStart
		for nameEnd < len(source) && isTagNameByte(source[nameEnd]) {
			nameEnd++
		}
		if nameEnd == nameStart {
			offset = start + 1
			continue
		}
		end := findStartTagEnd(source, nameEnd)
		if end < 0 {
			return tokens
		}
		rawName := strings.TrimSpace(source[nameStart:nameEnd])
		name := rawName
		if idx := strings.LastIndex(name, ":"); idx >= 0 {
			name = name[idx+1:]
		}
		attrs := make(map[string]string)
		for _, attrMatch := range attrRE.FindAllStringSubmatch(source[nameEnd:end], -1) {
			value := attrMatch[2]
			if value == "" {
				value = attrMatch[3]
			}
			attrName := attrMatch[1]
			if idx := strings.LastIndex(attrName, ":"); idx >= 0 {
				attrName = attrName[idx+1:]
			}
			attrs[lookupKey(attrName)] = strings.TrimSpace(value)
		}
		tokens = append(tokens, markupToken{Start: true, Local: name, Attrs: attrs})
		offset = end + 1 + markupRawTextLength(source[start:], rawName)
	}
	return tokens
}

func isMarkupWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func attributeFromToken(token markupToken) Attribute {
	attribute := Attribute{
		Name:        attr(token.Attrs, "name"),
		Type:        attr(token.Attrs, "type"),
		AssignTo:    attr(token.Attrs, "assignTo"),
		Required:    attr(token.Attrs, "required"),
		Default:     attr(token.Attrs, "default"),
		Description: attr(token.Attrs, "description"),
	}
	attribute.MergeReferences = dedupeMergeReferences(ExtractMergeReferences(attribute.AssignTo))
	return attribute
}

var mergeRE = regexp.MustCompile(`\{!\s*([^}]+?)\s*\}`)
var resourceInURLFORRE = regexp.MustCompile(`(?i)\$Resource\.([A-Za-z_][A-Za-z0-9_]*)`)
var urlforPathArgRE = regexp.MustCompile(`(?i)^URLFOR\s*\([^,]+,\s*['"]([^'"]+)['"]`)

func ExtractMergeReferences(value string) []MergeReference {
	matches := mergeRE.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return nil
	}
	refs := make([]MergeReference, 0, len(matches))
	for _, match := range matches {
		expr := strings.TrimSpace(match[1])
		refs = append(refs, classifyMergeExpression(expr))
	}
	return dedupeMergeReferences(refs)
}

func ResolveResourceURL(registry storage.MetadataRegistry, expr string) (string, bool) {
	ref := classifyMergeExpression(strings.TrimSpace(expr))
	if ref.Kind == "URLFOR" && ref.Root == "$Resource" {
		return resource.URLForStaticResource(registry, ref.Name, urlforPathArg(ref.Expression))
	}
	if ref.Kind == "StaticResource" && ref.Root == "$Resource" {
		return resource.URLForStaticResource(registry, ref.Name, "")
	}
	return "", false
}

func classifyMergeExpression(expr string) MergeReference {
	lower := strings.ToLower(expr)
	if strings.HasPrefix(lower, "urlfor") {
		ref := MergeReference{Kind: "URLFOR", Expression: expr}
		if match := resourceInURLFORRE.FindStringSubmatch(expr); len(match) == 2 {
			ref.Root = "$Resource"
			ref.Name = match[1]
		}
		return ref
	}
	for _, candidate := range []struct {
		prefix string
		kind   string
		root   string
	}{
		{"$Label.", "Label", "$Label"},
		{"$ObjectType.", "ObjectType", "$ObjectType"},
		{"$Resource.", "StaticResource", "$Resource"},
		{"$Site.", "Site", "$Site"},
	} {
		if strings.HasPrefix(lower, strings.ToLower(candidate.prefix)) {
			name := strings.TrimSpace(expr[len(candidate.prefix):])
			return MergeReference{Kind: candidate.kind, Expression: expr, Root: candidate.root, Name: name}
		}
	}
	return MergeReference{Kind: "ControllerExpression", Expression: expr, Name: expr}
}

func urlforPathArg(expr string) string {
	if match := urlforPathArgRE.FindStringSubmatch(strings.TrimSpace(expr)); len(match) == 2 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func dedupeMergeReferences(refs []MergeReference) []MergeReference {
	if len(refs) == 0 {
		return nil
	}
	seen := make(map[MergeReference]bool, len(refs))
	out := make([]MergeReference, 0, len(refs))
	for _, ref := range refs {
		if ref.Expression == "" {
			continue
		}
		if seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, ref)
	}
	return out
}

func attr(attrs map[string]string, name string) string {
	return strings.TrimSpace(attrs[lookupKey(name)])
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func nameFromPath(path, suffix string) string {
	base := filepath.Base(path)
	if (suffix == ".page" || suffix == ".component") && hasSuffixFold(base, suffix+"-meta.xml") {
		return base[:len(base)-len(suffix+"-meta.xml")]
	}
	if hasSuffixFold(base, suffix) {
		return base[:len(base)-len(suffix)]
	}
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func stripPageNamespace(name string) string {
	name = strings.TrimSpace(name)
	if idx := strings.Index(name, "__"); idx > 0 {
		return name[idx+len("__"):]
	}
	return name
}

func hasPrefixFold(value, prefix string) bool {
	return len(value) >= len(prefix) && strings.EqualFold(value[:len(prefix)], prefix)
}

func hasSuffixFold(value, suffix string) bool {
	return len(value) >= len(suffix) && strings.EqualFold(value[len(value)-len(suffix):], suffix)
}

func lookupKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
