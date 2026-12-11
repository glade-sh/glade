// Package slacklocal loads project assets for credential-free Slack simulation.
package slacklocal

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"gopkg.in/yaml.v3"
)

type Catalog struct {
	namespace string
	apps      map[string]*App
	appIDs    map[string]*App
	views     map[string]*View
}

type App struct {
	Name             string                  `yaml:"-"`
	Namespace        string                  `yaml:"-"`
	ID               string                  `yaml:"-"`
	Description      string                  `yaml:"description"`
	Commands         map[string]Registration `yaml:"commands"`
	GlobalShortcuts  map[string]Registration `yaml:"globalShortcuts"`
	MessageShortcuts map[string]Registration `yaml:"messageShortcuts"`
	Events           map[string]Registration `yaml:"events"`
}

type Registration struct {
	Action      Action `yaml:"action"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

type Action struct {
	Definition string         `yaml:"definition"`
	Properties map[string]any `yaml:"properties"`
}

func (a *Action) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
		a.Definition = node.Value
		return nil
	}
	type fields Action
	return node.Decode((*fields)(a))
}

func (a Action) ClassName() string {
	name, ok := strings.CutPrefix(strings.TrimSpace(a.Definition), "apex__action__")
	if !ok {
		return ""
	}
	return name
}

type View struct {
	Name          string                `yaml:"-"`
	Namespace     string                `yaml:"-"`
	Description   string                `yaml:"description"`
	Schema        ViewSchema            `yaml:"schema"`
	DataProviders map[string]DataSource `yaml:"dataproviders"`
	Components    []Component           `yaml:"components"`
}

type ViewSchema struct {
	Properties map[string]ViewProperty `yaml:"properties"`
}

type ViewProperty struct {
	Type         string `yaml:"type"`
	Required     bool   `yaml:"required"`
	DefaultValue any    `yaml:"defaultValue"`
}

type DataSource struct {
	Definition string         `yaml:"definition"`
	Properties map[string]any `yaml:"properties"`
}

func (d DataSource) Target() (className, methodName string) {
	name, ok := strings.CutPrefix(strings.TrimSpace(d.Definition), "apex__")
	if !ok {
		return "", ""
	}
	sep := strings.LastIndexByte(name, '.')
	if sep <= 0 || sep == len(name)-1 {
		return "", ""
	}
	return name[:sep], name[sep+1:]
}

type Component struct {
	Definition string            `yaml:"definition"`
	Name       string            `yaml:"name"`
	Visibility any               `yaml:"visibility"`
	Properties map[string]any    `yaml:"properties"`
	Events     map[string]Action `yaml:"events"`
	Components []Component       `yaml:"components"`
}

func (a *App) QualifiedName() string { return qualifiedName(a.Namespace, a.Name) }

func (v *View) QualifiedName() string { return qualifiedName(v.Namespace, v.Name) }

func qualifiedName(namespace, name string) string {
	if namespace == "" {
		return name
	}
	return namespace + "." + name
}

func (c *Catalog) App(name string) (*App, bool) {
	if c == nil {
		return nil, false
	}
	if app := lookupAsset(c.apps, c.namespace, name); app != nil {
		return app, true
	}
	app, ok := c.appIDs[strings.ToUpper(strings.TrimSpace(name))]
	return app, ok
}

func (c *Catalog) View(name string) (*View, bool) {
	if c == nil {
		return nil, false
	}
	view := lookupAsset(c.views, c.namespace, name)
	return view, view != nil
}

func lookupAsset[T any](assets map[string]*T, namespace, name string) *T {
	name = strings.ToLower(strings.TrimSpace(name))
	if namespace != "" && !strings.Contains(name, ".") {
		if asset := assets[strings.ToLower(qualifiedName(namespace, name))]; asset != nil {
			return asset
		}
	}
	return assets[name]
}

func (c *Catalog) AppNames() []string {
	if c == nil {
		return nil
	}
	names := make([]string, 0, len(c.apps))
	for _, app := range c.apps {
		names = append(names, app.QualifiedName())
	}
	sort.Strings(names)
	return names
}

func (c *Catalog) ViewNames() []string {
	if c == nil {
		return nil
	}
	names := make([]string, 0, len(c.views))
	for _, view := range c.views {
		names = append(names, view.QualifiedName())
	}
	sort.Strings(names)
	return names
}

var slackAppIDPattern = regexp.MustCompile(`^A[A-Z0-9]+$`)

// Load uses the project's observed inputs for both YAML and companion metadata.
// Only the app key and view target are interpreted from companion files.
func Load(p project.Project) (*Catalog, error) {
	catalog := &Catalog{
		namespace: p.Namespace,
		apps:      make(map[string]*App),
		appIDs:    make(map[string]*App),
		views:     make(map[string]*View),
	}
	if len(p.SlackAppFiles) == 0 && len(p.SlackViewFiles) == 0 {
		return catalog, nil
	}
	resolveNamespace := p.SourceNamespaceResolver()
	appMetas := companionPaths(p.Root, p.SlackAppMetas)
	for _, source := range p.SlackAppFiles {
		path := sourcePath(p.Root, source)
		app := &App{}
		if err := readYAML(p, path, app); err != nil {
			return nil, err
		}
		app.Name = componentName(path, ".slackapp")
		app.Namespace = resolveNamespace(path, p.Namespace)
		app.ID = app.QualifiedName()
		key := strings.ToLower(app.QualifiedName())
		if catalog.apps[key] != nil {
			return nil, fmt.Errorf("duplicate Slack app %s", app.QualifiedName())
		}
		if meta := appMetas[path]; meta != "" {
			var config struct {
				XMLName xml.Name `xml:"SlackApp"`
				AppKey  string   `xml:"appKey"`
			}
			if err := readXML(p, meta, &config); err != nil {
				return nil, err
			}
			if id := strings.TrimSpace(config.AppKey); slackAppIDPattern.MatchString(id) {
				if catalog.appIDs[id] != nil {
					return nil, fmt.Errorf("duplicate Slack app key for %s", app.QualifiedName())
				}
				app.ID = id
				catalog.appIDs[id] = app
			}
		}
		catalog.apps[key] = app
	}
	viewMetas := companionPaths(p.Root, p.SlackViewMetas)
	for _, source := range p.SlackViewFiles {
		path := sourcePath(p.Root, source)
		if meta := viewMetas[path]; meta != "" {
			var config struct {
				XMLName    xml.Name `xml:"ViewDefinition"`
				TargetType string   `xml:"targetType"`
			}
			if err := readXML(p, meta, &config); err != nil {
				return nil, err
			}
			if target := strings.TrimSpace(config.TargetType); target != "" && !strings.EqualFold(target, "slack") {
				continue
			}
		}
		view := &View{}
		if err := readYAML(p, path, view); err != nil {
			return nil, err
		}
		view.Name = componentName(path, ".view")
		view.Namespace = resolveNamespace(path, p.Namespace)
		key := strings.ToLower(view.QualifiedName())
		if catalog.views[key] != nil {
			return nil, fmt.Errorf("duplicate Slack view %s", view.QualifiedName())
		}
		catalog.views[key] = view
	}
	return catalog, nil
}

func sourcePath(root, path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return filepath.Clean(path)
}

func companionPaths(root string, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	for _, path := range paths {
		path = sourcePath(root, path)
		// Project discovery already validated the case-insensitive suffix.
		out[path[:len(path)-len("-meta.xml")]] = path
	}
	return out
}

func componentName(path, suffix string) string {
	name := filepath.Base(path)
	return name[:len(name)-len(suffix)]
}

func readYAML(p project.Project, path string, dst any) error {
	data, err := p.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read Slack metadata %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("invalid Slack YAML in %s", path)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("Slack YAML must contain one document in %s", path)
	}
	return nil
}

func readXML(p project.Project, path string, dst any) error {
	data, err := p.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read Slack companion metadata %s: %w", path, err)
	}
	if err := xml.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("invalid Slack companion XML in %s", path)
	}
	return nil
}
