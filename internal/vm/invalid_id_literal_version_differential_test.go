package vm

import "testing"

// NATIVE literal StringException internal/apextest/testdata/conformance/g2p_apex/org-g2p-022.tsv:78 anonymous 49.0
// NATIVE variable StringException internal/apextest/testdata/conformance/g2p_apex/org-g2p-022.tsv:89 anonymous 53.0
func TestInvalidIDLiteralVersionDifferential(t *testing.T) {
	cases := []struct{ name, api, source string }{
		{"literal-bang", "53.0", `String observed;try{Id x='!!!!!!!!!!!!!!!';}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: !!!!!!!!!!!!!!!',observed);`},
		{"literal-hash", "53.0", `String observed;try{Id x='###############';}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: ###############',observed);`},
		{"older-api", "49.0", `String observed;try{Id x='!!!!!!!!!!!!!!!';}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: !!!!!!!!!!!!!!!',observed);`},
		{"variable", "53.0", `String text='!!!!!!!!!!!!!!!';String observed;try{Id x=text;}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: !!!!!!!!!!!!!!!',observed);`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = New(nil).Execute(p); err != nil {
				t.Fatal(err)
			}
		})
	}
}
