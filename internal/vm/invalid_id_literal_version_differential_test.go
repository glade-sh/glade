package vm

import "testing"

// Older APIs and variables retain their length-based conversion behavior.
func TestInvalidIDLiteralVersionDifferential(t *testing.T) {
	cases := []struct{ name, api, source string }{
		{"literal-bang", "53.0", `String observed;try{Id x='!!!!!!!!!!!!!!!';}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: !!!!!!!!!!!!!!!',observed);`},
		{"literal-hash", "53.0", `String observed;try{Id x='###############';}catch(Exception e){observed=e.getTypeName()+'|'+e.getMessage();}System.assertEquals('System.StringException|Invalid id: ###############',observed);`},
		{"older-api", "49.0", `Id x='!!!!!!!!!!!!!!!';System.assertEquals('!!!!!!!!!!!!!!!AAA',String.valueOf(x));`},
		{"variable", "53.0", `String text='!!!!!!!!!!!!!!!';Id x=text;System.assertEquals('!!!!!!!!!!!!!!!AAA',String.valueOf(x));`},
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
