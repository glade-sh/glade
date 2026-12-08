package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// TestCryptoJweMalformedHeaderNativeConformance in apextest records the saved
// Apex exceptions from a PlatformEncryption org at both ends of this range.
func TestCryptoParseJweMalformedHeaderInSavedApex(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		for _, tc := range []struct{ name, compact, message string }{
			{"short", "a.b.c.d.e", "Input byte[] should at least have 2 bytes for base64 bytes"},
			{"illegal", "!invalid!.b.c.d.e", "Illegal base64 character 21"},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				org := storage.NewOrgState()
				org.Features = []string{"PlatformEncryption"}
				machine := New(nil)
				machine.SetOrg(&org)
				machine.EnableTestContext()
				machine.currentMethod = Method{ClassName: "JweHeaderProbe", APIVersion: api}
				source := fmt.Sprintf(`
try {
    Crypto.parseJwe(Blob.valueOf('%s'));
    System.assert(false, 'Expected SecurityException');
} catch (SecurityException fault) {
    System.assertEquals('JWE parsing failed: %s', fault.getMessage());
}`, tc.compact, tc.message)
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.ExecuteTestInClass(program, "JweHeaderProbe"); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
