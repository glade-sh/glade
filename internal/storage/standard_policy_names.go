package storage

import (
	"maps"
	"slices"
	"strings"
)

// Policy names are lower case and field names are not, so finding one policy
// name takes a pass over the fields of the definition. An org build asks for
// thousands. The indexes here find all names of a policy in one pass.

// policyFeatureNameLimit is the number of feature-enabled names a policy can
// have for the index. The largest has 148.
const policyFeatureNameLimit = 512

type policyFeatureNames [policyFeatureNameLimit / 64]uint64

// indexNames prepares the indexes of a policy that is complete.
func (policy *standardFieldPolicyObject) indexNames() {
	if len(policy.featureEnabledFields) <= policyFeatureNameLimit {
		policy.featureOrdinals = make(map[string]int, len(policy.featureEnabledFields))
		for ordinal, name := range slices.Sorted(maps.Keys(policy.featureEnabledFields)) {
			policy.featureOrdinals[name] = ordinal
		}
	}
	policy.removable = make(map[string]bool, len(policy.absent)+len(policy.plainDeveloperAbsent)+len(policy.gates))
	list := func(name string) {
		// These names can resolve to a field of another name.
		if strings.EqualFold(name, "Id") || strings.Contains(name, "__") {
			policy.removable = nil
		}
		if policy.removable != nil {
			policy.removable[name] = true
		}
	}
	for name := range policy.absent {
		list(name)
	}
	for name := range policy.plainDeveloperAbsent {
		list(name)
	}
	for name := range policy.gates {
		list(name)
	}
}

// presentFeatureNames returns the feature-enabled names a field has.
func (policy *standardFieldPolicyObject) presentFeatureNames(fields map[string]Field) policyFeatureNames {
	var present policyFeatureNames
	if len(policy.featureOrdinals) == 0 {
		return present
	}
	for name := range fields {
		if ordinal, listed := standardPolicyLookup(policy.featureOrdinals, name); listed {
			present[ordinal/64] |= 1 << (ordinal % 64)
		}
	}
	return present
}

// has reports that a field is known to have the policy's feature-enabled name.
// Without the report the name may still resolve to a field.
func (policy *standardFieldPolicyObject) has(present *policyFeatureNames, name string) bool {
	ordinal, listed := policy.featureOrdinals[name]
	return listed && present[ordinal/64]&(1<<(ordinal%64)) != 0
}

// removeDisabledPolicyFields removes the fields of a definition that its policy
// lists and its features do not enable. It returns false, with nothing done,
// for a definition or a policy whose names need the full resolver.
func (policy *standardFieldPolicyObject) removeDisabledPolicyFields(definition *ObjectDefinition, signature string) bool {
	if policy.removable == nil {
		return false
	}
	if len(policy.removable) == 0 {
		return true
	}
	listed := make(map[string]string)
	for name := range definition.Fields {
		if removable, _ := standardPolicyLookup(policy.removable, name); !removable {
			continue
		}
		key := strings.ToLower(name)
		if _, twice := listed[key]; twice {
			return false
		}
		listed[key] = name
	}
	for key, name := range listed {
		if !standardOptionalFieldEnabledForDefinition(*definition, key, signature) {
			delete(definition.Fields, name)
		}
	}
	return true
}
