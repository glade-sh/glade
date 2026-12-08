package lsp

import (
	"path/filepath"

	"github.com/glade-sh/glade/internal/typesys"
)

type documentDeclarations struct {
	types    []*typesys.TypeSymbol
	triggers []*typesys.TriggerSymbol
}

func (g *generation) buildDeclarationLookups() {
	g.typesByName = make(map[string]*typesys.TypeSymbol, len(g.index.Types))
	byPath := make(map[string]documentDeclarations, len(g.index.Types)+len(g.index.Triggers))
	absolute := true
	for i := range g.index.Types {
		typ := &g.index.Types[i]
		name := caseFoldKey(typ.Name)
		if g.typesByName[name] == nil {
			g.typesByName[name] = typ
		}
		if typ.File == "" {
			continue
		}
		if !filepath.IsAbs(pathFromURI(DocumentURI(typ.File))) {
			absolute = false
			continue
		}
		path := canonicalDocumentPath(typ.File)
		decls := byPath[path]
		decls.types = append(decls.types, typ)
		byPath[path] = decls
	}
	for i := range g.index.Triggers {
		trigger := &g.index.Triggers[i]
		if trigger.File == "" {
			continue
		}
		if !filepath.IsAbs(pathFromURI(DocumentURI(trigger.File))) {
			absolute = false
			continue
		}
		path := canonicalDocumentPath(trigger.File)
		decls := byPath[path]
		decls.triggers = append(decls.triggers, trigger)
		byPath[path] = decls
	}
	if absolute {
		g.declarationsByPath = byPath
	}
}

func (g *generation) declarationsForDocument(uri DocumentURI) ([]*typesys.TypeSymbol, []*typesys.TriggerSymbol) {
	if uri == "" {
		return nil, nil
	}
	path := pathFromURI(uri)
	g.declarationsOnce.Do(g.buildDeclarationLookups)
	if g.declarationsByPath != nil {
		key := canonicalDocumentPath(string(uri))
		if key == canonicalDocumentPath(path) && path != "" {
			decls := g.declarationsByPath[key]
			return decls.types, decls.triggers
		}
	}

	// Relative indexed paths depend on the current working directory. Also
	// keep both spellings when a URI and its decoded path normalize differently.
	var decls documentDeclarations
	matches := func(file string) bool {
		return sameDocument(path, file) || sameDocument(string(uri), file)
	}
	for i := range g.index.Types {
		typ := &g.index.Types[i]
		if matches(typ.File) {
			decls.types = append(decls.types, typ)
		}
	}
	for i := range g.index.Triggers {
		trigger := &g.index.Triggers[i]
		if matches(trigger.File) {
			decls.triggers = append(decls.triggers, trigger)
		}
	}
	return decls.types, decls.triggers
}
