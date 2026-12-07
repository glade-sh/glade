package apextest

import (
	"path/filepath"
	"testing"
)

// The version grid ran the saved GladeJweObservation probe as an @IsTest
// method in a Developer scratch org created without features, at every API
// from 50.0 through 68.0. Every row reached the JWE part count check:
// "eyJhbGciOiJFTE0xMjgifQ.e30." counts two parts (the trailing empty part is
// dropped) and fails before the closed key-service gate. Only anonymous
// captures (api68_native crypto-jwe) record that gate for parseJwe, so it stays
// for anonymous Apex and for inputs that pass the part count.
func TestCryptoParseJwePartCountBeforeGateInTests(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "crypto_jwe_symbol")
	const want = "Assertion Failed: JWE_OBS|probe=parseJwe68|EXC|System.SecurityException|Invalid JWE compact serialization. Expected 5 dot-separated parts, got 2"
	for _, api := range []string{"50.0", "59.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			runCryptoJweProbeClass(t, dir, "GladeJweObservation", "parseJweSymbolShape", api, want, `{"edition":"Developer"}`)
		})
	}
}
