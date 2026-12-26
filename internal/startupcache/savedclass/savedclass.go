// Package vm keeps the form in which the test cache saves classes.
//
// Gob writes the names of types and fields, and their order, into every file. It
// skips a field that the reader does not have, so a value whose layout changed
// would come back without its collections and without an error. These types stay
// as they are when the VM's own types change: a file means the same to every
// version.
//
// The package has the name of the VM's own package because gob also writes names
// like map[string]vm.Field. Import it as savedclass.
package vm

import live "github.com/glade-sh/glade/internal/vm"

// Value is the saved form of vm.Value.
type Value struct {
	Kind          string
	Int           int64
	Decimal       float64
	Bool          bool
	Text          string
	Type          string
	Static        string
	Runtime       string
	Ref           uint64
	ExplicitScale bool
	Fields        map[string]Value
	List          []Value
	Set           []Value
	Map           map[string]Value
	MapKeys       map[string]Value
	MapOrder      []string
}

// Field is the saved form of vm.Field.
type Field struct {
	SourceUnit        string
	Name              string
	Type              string
	Static            bool
	Value             Value
	InitialValue      Value
	Access            string
	Modifiers         []string
	Property          bool
	Getter            *live.Method
	Setter            *live.Method
	HasGetter         bool
	HasSetter         bool
	File              string
	Dependency        bool
	StorageName       string
	InitializerLine   int
	InitializerColumn int
}

// Class is the saved form of vm.Class.
type Class struct {
	SourceUnit           string
	PlatformType         bool
	Name                 string
	Namespace            string
	APIVersion           string
	SavedAPIVersion      string
	SuperClass           string
	Interfaces           []string
	Fields               map[string]Field
	StaticFields         map[string]Field
	FieldOrder           []string
	StaticFieldOrder     []string
	Methods              map[string]live.Method
	Constructors         []live.Method
	StaticInitializers   []live.Method
	InstanceInitializers []live.Method
	EnumValues           []string
	Access               string
	Modifiers            []string
	IsAbstract           bool
	IsInterface          bool
	IsTest               bool
	Nested               bool
	Dependency           bool
}

// SaveClasses gives classes their saved form.
func SaveClasses(classes []live.Class) []Class {
	if classes == nil {
		return nil
	}
	out := make([]Class, len(classes))
	for i := range classes {
		c := &classes[i]
		out[i] = Class{
			SourceUnit: c.SourceUnit, PlatformType: c.PlatformType, Name: c.Name, Namespace: c.Namespace,
			APIVersion: c.APIVersion, SavedAPIVersion: c.SavedAPIVersion, SuperClass: c.SuperClass, Interfaces: c.Interfaces,
			Fields: saveFields(c.Fields), StaticFields: saveFields(c.StaticFields),
			FieldOrder: c.FieldOrder, StaticFieldOrder: c.StaticFieldOrder,
			Methods: c.Methods, Constructors: c.Constructors,
			StaticInitializers: c.StaticInitializers, InstanceInitializers: c.InstanceInitializers,
			EnumValues: c.EnumValues, Access: c.Access, Modifiers: c.Modifiers,
			IsAbstract: c.IsAbstract, IsInterface: c.IsInterface, IsTest: c.IsTest, Nested: c.Nested, Dependency: c.Dependency,
		}
	}
	return out
}

// RestoreClasses is the way back from SaveClasses.
func RestoreClasses(classes []Class) []live.Class {
	if classes == nil {
		return nil
	}
	out := make([]live.Class, len(classes))
	for i := range classes {
		c := &classes[i]
		out[i] = live.Class{
			SourceUnit: c.SourceUnit, PlatformType: c.PlatformType, Name: c.Name, Namespace: c.Namespace,
			APIVersion: c.APIVersion, SavedAPIVersion: c.SavedAPIVersion, SuperClass: c.SuperClass, Interfaces: c.Interfaces,
			Fields: restoreFields(c.Fields), StaticFields: restoreFields(c.StaticFields),
			FieldOrder: c.FieldOrder, StaticFieldOrder: c.StaticFieldOrder,
			Methods: c.Methods, Constructors: c.Constructors,
			StaticInitializers: c.StaticInitializers, InstanceInitializers: c.InstanceInitializers,
			EnumValues: c.EnumValues, Access: c.Access, Modifiers: c.Modifiers,
			IsAbstract: c.IsAbstract, IsInterface: c.IsInterface, IsTest: c.IsTest, Nested: c.Nested, Dependency: c.Dependency,
		}
	}
	return out
}

func saveFields(fields map[string]live.Field) map[string]Field {
	if fields == nil {
		return nil
	}
	out := make(map[string]Field, len(fields))
	for name, f := range fields {
		out[name] = Field{
			SourceUnit: f.SourceUnit, Name: f.Name, Type: f.Type, Static: f.Static,
			Value: SaveValue(f.Value), InitialValue: SaveValue(f.InitialValue),
			Access: f.Access, Modifiers: f.Modifiers, Property: f.Property,
			Getter: f.Getter, Setter: f.Setter, HasGetter: f.HasGetter, HasSetter: f.HasSetter,
			File: f.File, Dependency: f.Dependency, StorageName: f.StorageName,
			InitializerLine: f.InitializerLine, InitializerColumn: f.InitializerColumn,
		}
	}
	return out
}

func restoreFields(fields map[string]Field) map[string]live.Field {
	if fields == nil {
		return nil
	}
	out := make(map[string]live.Field, len(fields))
	for name, f := range fields {
		out[name] = live.Field{
			SourceUnit: f.SourceUnit, Name: f.Name, Type: f.Type, Static: f.Static,
			Value: RestoreValue(f.Value), InitialValue: RestoreValue(f.InitialValue),
			Access: f.Access, Modifiers: f.Modifiers, Property: f.Property,
			Getter: f.Getter, Setter: f.Setter, HasGetter: f.HasGetter, HasSetter: f.HasSetter,
			File: f.File, Dependency: f.Dependency, StorageName: f.StorageName,
			InitializerLine: f.InitializerLine, InitializerColumn: f.InitializerColumn,
		}
	}
	return out
}

// SaveValue gives a value its saved form. Like gob before, it keeps the exported
// fields and drops the marks that only the VM knows.
func SaveValue(v live.Value) Value {
	out := Value{
		Kind: string(v.Kind), Int: v.Int, Decimal: v.Decimal, Bool: v.Bool, Text: v.Text,
		Type: v.Type, Static: v.Static, Runtime: v.Runtime, Ref: v.Ref, ExplicitScale: v.ExplicitScale,
	}
	if v.Fields != nil {
		out.Fields = convertMap(v.Fields, SaveValue)
	}
	if v.Coll != nil {
		out.List = convertSlice(v.Coll.GetList(), SaveValue)
		out.Set = convertSlice(v.Coll.GetSet(), SaveValue)
		out.Map = convertMap(v.Coll.GetMap(), SaveValue)
		out.MapKeys = convertMap(v.Coll.GetMapKeys(), SaveValue)
		out.MapOrder = v.Coll.GetMapOrder()
	}
	return out
}

// RestoreValue is the way back from SaveValue.
func RestoreValue(v Value) live.Value {
	return live.Value{
		Kind: live.ValueKind(v.Kind), Int: v.Int, Decimal: v.Decimal, Bool: v.Bool, Text: v.Text,
		Type: v.Type, Static: v.Static, Runtime: v.Runtime, Ref: v.Ref, ExplicitScale: v.ExplicitScale,
		Fields: convertMap(v.Fields, RestoreValue),
		Coll: live.NewColl(live.Coll{
			List: convertSlice(v.List, RestoreValue), Set: convertSlice(v.Set, RestoreValue),
			Map: convertMap(v.Map, RestoreValue), MapKeys: convertMap(v.MapKeys, RestoreValue),
			MapOrder: v.MapOrder,
		}),
	}
}

func convertSlice[A, B any](in []A, convert func(A) B) []B {
	if in == nil {
		return nil
	}
	out := make([]B, len(in))
	for i := range in {
		out[i] = convert(in[i])
	}
	return out
}

func convertMap[A, B any](in map[string]A, convert func(A) B) map[string]B {
	if in == nil {
		return nil
	}
	out := make(map[string]B, len(in))
	for name, value := range in {
		out[name] = convert(value)
	}
	return out
}
