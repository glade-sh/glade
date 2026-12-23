package sema

import (
	"maps"
	"slices"

	"github.com/glade-sh/glade/internal/schema"
)

// queryAddedObjects are the objects a query check met that the project does not
// declare: standard objects, and the share object of a parent. The check of one
// source enters them here while the checks of other sources read the checker's
// own tables.
type queryAddedObjects struct {
	objects        map[string]schema.Object
	providers      map[string]semaSObjectFieldProvider
	declaredFields map[string]int
	order          []schema.Object // as they were added
	replaced       bool            // one took the place of an object that was known
}

func newQueryAddedObjects() *queryAddedObjects {
	return &queryAddedObjects{
		objects:        make(map[string]schema.Object),
		providers:      make(map[string]semaSObjectFieldProvider),
		declaredFields: make(map[string]int),
	}
}

// clone returns a copy that further additions do not reach. The copy of nil is
// empty.
func (a *queryAddedObjects) clone() *queryAddedObjects {
	if a == nil {
		return newQueryAddedObjects()
	}
	return &queryAddedObjects{maps.Clone(a.objects), maps.Clone(a.providers), maps.Clone(a.declaredFields), slices.Clone(a.order), a.replaced}
}

// reachOtherSources reports that the check of another source could answer
// differently with the additions of this one in place. A bare standard object
// and the Name object do not count: every check finds them by itself, and no
// search for another name ends at them.
func (a *queryAddedObjects) reachOtherSources() bool {
	return a.replaced || slices.ContainsFunc(a.order, func(object schema.Object) bool {
		return semaIsCustomAPIName(object.Name) || len(object.Fields) != 0 && object.Name != "Name"
	})
}

func (c querySemanticsChecker) knownObject(key string) (schema.Object, bool) {
	if c.added != nil {
		if object, ok := c.added.objects[key]; ok {
			return object, true
		}
	}
	object, ok := c.objects[key]
	return object, ok
}

func (c querySemanticsChecker) provider(key string) semaSObjectFieldProvider {
	if c.added != nil {
		if provider, ok := c.added.providers[key]; ok {
			return provider
		}
	}
	return c.providers[key]
}

func (c querySemanticsChecker) declaredFieldCount(key string) int {
	if c.added != nil {
		if count, ok := c.added.declaredFields[key]; ok {
			return count
		}
	}
	return c.declaredFields[key]
}

// eachObject calls visit with every known object until visit returns false.
func (c querySemanticsChecker) eachObject(visit func(schema.Object) bool) {
	if c.added != nil {
		for _, object := range c.added.objects {
			if !visit(object) {
				return
			}
		}
	}
	for key, object := range c.objects {
		if c.added != nil {
			if _, replaced := c.added.objects[key]; replaced {
				continue
			}
		}
		if !visit(object) {
			return
		}
	}
}
