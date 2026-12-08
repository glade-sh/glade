package vm

import "testing"

func TestDateValueOfQualifiedObjectNull(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"local", `System.Object input = null; System.assertEquals(null, Date.valueOf(input));`},
		{"cast", `System.assertEquals(null, Date.valueOf((System.Object)null));`},
	}
	for _, apiVersion := range []string{"62.0", "67.0", "68.0"} {
		for _, tc := range cases {
			t.Run(apiVersion+"/"+tc.name, func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: apiVersion})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := New(nil).Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
