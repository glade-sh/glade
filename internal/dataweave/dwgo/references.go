package dwgo

import (
	"slices"
	"strings"
)

// Only measured export restrictions belong here. Missing implementations
// in the local builtin registry do not establish a deployment error.
var unavailableExports = map[string]map[string]bool{
	"dw::Core": {"exp": true},
	mathModule: {"exp": true, "sqrt": true},
}

var legacyExportErrors = map[string]map[string]string{
	mimeModule: {"fromString": "`fromString` requires runtime version `2.7.0`, but your version level is `2.5.3`."},
}

// ResourceSet checks imports against declarations in the same namespace.
// Syntax outside the local parser's coverage leaves a module's exports unknown.
type ResourceSet struct {
	scopes map[string]map[string]*program
}

func (r *ResourceSet) Add(namespace, name, source, api string) {
	if r.scopes == nil {
		r.scopes = make(map[string]map[string]*program)
	}
	ns := strings.ToLower(namespace)
	if r.scopes[ns] == nil {
		r.scopes[ns] = make(map[string]*program)
	}
	r.scopes[ns][name], _ = parseResource(source, api)
}

func (r *ResourceSet) Check(namespace, name string) error {
	modules := r.scopes[strings.ToLower(namespace)]
	return checkReferences(modules[name], modules)
}

// CheckResourceReferences checks an isolated script with no project context.
func CheckResourceReferences(source, api string) error {
	p, _ := parseResource(source, api)
	return checkReferences(p, nil)
}

// The first import that exports a name wins. Standard wildcards are lazy.
type importScope struct {
	named     map[string]importDecl
	wildcards []string
}

func (s *importScope) claim(imp importDecl) bool {
	name := imp.bindingName()
	if _, exists := s.named[name]; exists {
		return false
	}
	var e evaluator
	for _, module := range s.wildcards {
		if _, ok := e.standard(module, name); ok {
			return false
		}
	}
	if s.named == nil {
		s.named = make(map[string]importDecl)
	}
	s.named[name] = imp
	return true
}

type referenceCheck struct {
	legacy  bool
	aliases map[string]string
	importScope
	opaque   bool
	locals   map[string]int
	messages []string
}

func checkReferences(p *program, modules map[string]*program) error {
	if p == nil {
		return nil
	}
	c := referenceCheck{
		legacy:  p.legacy,
		aliases: make(map[string]string),
		locals:  make(map[string]int),
	}
	for _, imp := range p.imports {
		// A missing or unparsed module could own a later unqualified name.
		if c.opaque && imp.name != "" {
			continue
		}
		switch imp.name {
		case "":
			c.aliases[imp.bindingName()] = imp.module
		case "*":
			if isStandardModule(imp.module) {
				for name := range legacyExportErrors[imp.module] {
					c.claim(importDecl{module: imp.module, name: name})
				}
				c.wildcards = append(c.wildcards, imp.module)
			} else if mod := modules[imp.module]; mod != nil && !mod.hasTypeAliases {
				for _, d := range mod.declarations {
					c.claim(importDecl{module: imp.module, name: d.name})
				}
			} else {
				c.opaque = true
			}
		default:
			c.claim(imp)
		}
	}
	for name := range p.inputs {
		c.locals[name]++
	}
	for _, decl := range p.declarations {
		c.locals[decl.name]++
	}
	for _, decl := range p.declarations {
		c.bind(decl.params, 1)
		for _, arg := range decl.defaults {
			c.visit(arg)
		}
		c.visit(decl.body)
		c.bind(decl.params, -1)
	}
	c.visit(p.body)
	// An absent export also invalidates the import itself. A versioned
	// export may be imported without referencing it.
	for _, imp := range p.imports {
		if unavailableExports[imp.module][imp.name] {
			c.unresolved(imp.name)
		}
	}
	if len(c.messages) > 0 {
		return compileDiagnostic(strings.Join(c.messages, "\n"))
	}
	return nil
}

func (c *referenceCheck) bind(names []string, delta int) {
	for _, name := range names {
		c.locals[name] += delta
	}
}

func (c *referenceCheck) unresolved(name string) {
	message := "Unable to resolve reference of: `" + name + "`."
	if !slices.Contains(c.messages, message) {
		c.messages = append(c.messages, message)
	}
}

func (c *referenceCheck) reference(name string, infix bool) {
	if c.locals[name] > 0 {
		return
	}
	module, member := "dw::Core", name
	if i := strings.LastIndex(name, "::"); i >= 0 {
		module, member = name[:i], name[i+2:]
		if alias, ok := c.aliases[module]; ok {
			module = alias
		}
	} else if imp, ok := c.named[name]; ok {
		module, member = imp.module, imp.name
	} else {
		if c.opaque {
			return
		}
		// A standard wildcard can export functions outside our registry.
		if infix && len(c.wildcards) == 0 {
			var e evaluator
			if _, ok := e.standard(module, name); !ok {
				c.unresolved(name)
				return
			}
		}
	}
	if unavailableExports[module][member] {
		c.unresolved(name)
	} else if message := legacyExportErrors[module][member]; c.legacy && message != "" {
		c.messages = append(c.messages, message)
	}
}

func (c *referenceCheck) visit(expr *expression) {
	if expr == nil || len(c.messages) != 0 {
		return
	}
	switch expr.kind {
	case exprName, exprInfixCall:
		c.reference(expr.text, expr.kind == exprInfixCall)
	case exprLambda:
		c.bind(expr.names, 1)
		defer c.bind(expr.names, -1)
	case exprDo:
		for _, item := range expr.items {
			c.locals[item.key.value.text]++
		}
		defer func() {
			for _, item := range expr.items {
				c.locals[item.key.value.text]--
			}
		}()
	case exprUpdateField:
		c.visit(expr.args[0])
		c.bind(expr.names, 1)
		c.visit(expr.args[1])
		c.bind(expr.names, -1)
		return
	case exprMatch:
		c.visit(expr.args[0])
		for i := 1; i+1 < len(expr.args); i += 2 {
			pattern := expr.args[i]
			c.visit(pattern)
			if pattern != nil {
				c.bind(pattern.names, 1)
			}
			c.visit(expr.args[i+1])
			if pattern != nil {
				c.bind(pattern.names, -1)
			}
		}
		return
	}
	for _, arg := range expr.defaults {
		c.visit(arg)
	}
	for _, arg := range expr.args {
		c.visit(arg)
	}
	c.items(expr.items)
}

func (c *referenceCheck) items(items []objectItem) {
	for _, item := range items {
		c.visit(item.key)
		c.visit(item.condition)
		c.visit(item.value)
		c.items(item.attrs)
	}
}
