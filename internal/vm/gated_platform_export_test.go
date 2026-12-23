package vm

import "fmt"

// GatedPlatformBindsForTest counts the gated stub classes bound so far.
func GatedPlatformBindsForTest() int64 { return gatedPlatformBinds.Load() }

// ClassAnswersForTest lists what a name means to each search that can find a
// gated stub class.
func (vm *VM) ClassAnswersForTest(name string) string {
	class := func(c Class, ok bool) string {
		return fmt.Sprintf("%s.%s %v %d", c.Namespace, c.Name, ok, len(c.EnumValues))
	}
	exact, exactOK := vm.lookupClass(name)
	enum, enumOK := vm.resolveEnumClass(name)
	resolved, resolvedOK := vm.resolveClassName(name)
	unique, uniqueOK := vm.resolveUniqueNestedTypeName(name)
	only, onlyOK := vm.resolveOnlyNestedTypeName(name)
	return fmt.Sprintf("class %s; enum %s; name %q %v; nested %q %v; only %q %v; enums %q",
		class(exact, exactOK), class(enum, enumOK), resolved, resolvedOK, unique, uniqueOK, only, onlyOK, vm.enumSuffixClassCandidates(name))
}
