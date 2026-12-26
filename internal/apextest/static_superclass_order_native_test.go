package apextest

import "testing"

// TestStaticSuperclassOrderNativeConformance logs the static code of classes
// with superclasses. StoFormsTest holds single forms, SsoOrder*Test random
// families of four classes that use each other in every part of their code.
//
// NATIVE static code of superclasses testdata/conformance/static-superclass-order/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestStaticSuperclassOrderNativeConformance(t *testing.T) {
	inBothTiers(t, nativeJobRows{set: "static-superclass-order", versions: 4, ends: "SsoOrder"}.check)
}
