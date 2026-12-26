package vm

import (
	"slices"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
)

// bfew keeps a few answers of one place in a bound body, for example one for
// each class of object that comes by. All VMs of a class generation read it
// without a lock, so an answer never changes once it is kept.
type bfew[T any] struct{ kept atomic.Pointer[[]*T] }

const boundFew = 4

func (k *bfew[T]) all() []*T {
	if kept := k.kept.Load(); kept != nil {
		return *kept
	}
	return nil
}

func (k *bfew[T]) full() bool { return len(k.all()) >= boundFew }

// add keeps one more answer, unless the place has enough or another VM was
// faster.
func (k *bfew[T]) add(answer *T) {
	old := k.kept.Load()
	var kept []*T
	if old != nil {
		kept = *old
	}
	if len(kept) < boundFew {
		next := append(slices.Clone(kept), answer)
		k.kept.CompareAndSwap(old, &next)
	}
}

// bpool holds the methods, properties and classes that places keep, once for
// all places of a class generation. Each is several hundred bytes.
type bpool struct{ methods, fields, classes sync.Map }

type bmethodKey struct {
	first       *ir.Instruction
	class, name string
}

func (p *bpool) method(m *Method) *Method {
	if len(m.Program.Instructions) == 0 {
		own := *m
		return &own
	}
	key := bmethodKey{&m.Program.Instructions[0], m.ClassName, m.Name}
	if kept, ok := p.methods.Load(key); ok {
		return kept.(*Method)
	}
	own := *m
	kept, _ := p.methods.LoadOrStore(key, &own)
	return kept.(*Method)
}

// property keeps a field that has a getter.
func (p *bpool) property(field *Field) *Field {
	if kept, ok := p.fields.Load(field.Getter); ok {
		return kept.(*Field)
	}
	own := *field
	kept, _ := p.fields.LoadOrStore(field.Getter, &own)
	return kept.(*Field)
}

func (p *bpool) class(class *Class) *Class {
	if kept, ok := p.classes.Load(class.Name); ok {
		return kept.(*Class)
	}
	own := *class
	kept, _ := p.classes.LoadOrStore(class.Name, &own)
	return kept.(*Class)
}
