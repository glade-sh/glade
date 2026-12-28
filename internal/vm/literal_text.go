package vm

// NATIVE heap_equal_texts/org.tsv:38-49,102-105,222-225,242-245,286-289.
// String literals carry a marker, never a pooled backing. The marker is
// immutable and retains no text. Only the current sample compares contents.
var literalMarker bool

func (vm *VM) literalString(text string) Value {
	v := String(text)
	if vm.heapMaySample {
		v = sourceLiteral(v)
	}
	return v
}

func sourceLiteral(v Value) Value {
	if v.Kind == ValueString {
		v.optionalChecked = &literalMarker
	}
	return v
}

func (s *heapVisitSet) visitText(v Value) bool {
	counted := s.visitString(v.Text)
	// Unversioned probes and limit checks use backing identity, as
	// does the incremental account. Content sharing is a native reading.
	if s.nativeValues && s.sampleStrings && !s.enforcing && v.optionalChecked == &literalMarker {
		if s.literals == nil {
			s.literals = make(map[string]bool)
		}
		counted = counted || s.literals[v.Text]
		s.literals[v.Text] = true
	}
	return counted
}

// MarkFoldedLiteral is shared by project compilation and cache restore.
// A folded source initializer fills both slots. A runtime write, an
// unbound field or an Id conversion does not prove literal origin.
func (f *Field) MarkFoldedLiteral() {
	if f.File == "" || f.Name == "" || f.Dependency || f.InitialValue.Kind != ValueString || f.Value.Kind != ValueString ||
		f.Value.Text != f.InitialValue.Text || heapIDHandle(f.Value) || heapIDHandle(f.InitialValue) {
		return
	}
	f.InitialValue = sourceLiteral(f.InitialValue)
	f.Value = sourceLiteral(f.Value)
}

// RestoreLiteralText runs before publishing either cache format.
func RestoreLiteralText(_ map[string]Method, classes []Class, _ []Trigger) {
	for i := range classes {
		c := &classes[i]
		if c.PlatformType || c.Dependency {
			continue
		}
		for _, fields := range []map[string]Field{c.StaticFields, c.Fields} {
			for name, f := range fields {
				if f.InitialValue.Kind == ValueString {
					f.MarkFoldedLiteral()
					fields[name] = f
				}
			}
		}
	}
}
