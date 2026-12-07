package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestCryptoJweMalformedHeaderNativeConformance(t *testing.T) {
	// The grid's malformed JWE test passed on Salesforce because it caught
	// an Apex exception. The PlatformEncryption scratch capture confirmed
	// the type and message at source APIs 50, 62, 66, 67, and 68.
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["PlatformEncryption"]}`)
			path := filepath.Join(root, "force-app/main/default/classes/JweHeaderProbe.cls")
			writeFile(t, path, `
@IsTest private class JweHeaderProbe {
    @IsTest static void shortHeader() {
        expectSecurityException('a.b.c.d.e', 'Input byte[] should at least have 2 bytes for base64 bytes');
    }
    @IsTest static void illegalHeader() {
        expectSecurityException('!invalid!.b.c.d.e', 'Illegal base64 character 21');
    }
    private static void expectSecurityException(String token, String message) {
        try {
            Crypto.parseJwe(Blob.valueOf(token));
        } catch (SecurityException fault) {
            System.assertEquals('JWE parsing failed: ' + message, fault.getMessage());
            return;
        }
        System.assert(false, 'Expected SecurityException');
    }
}
`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"JweHeaderProbe"}, NoDiskCache: true, Parallelism: 1})
			if summary := report.Summary(); summary.Total != 2 || summary.Passed != 2 {
				for _, suite := range report.Suites {
					for _, result := range suite.Cases {
						t.Logf("%s: %+v", result.MethodName, result.Problem)
					}
				}
				t.Fatalf("malformed-header observations: %+v", summary)
			}
		})
	}
}
