package vm

import "testing"

// The sweep crosses the API 53/54 change in Date.valueOf(Datetime).
// The retained hour is UTC even when the original Datetime was built locally.
func TestDateValueOfLegacyHour(t *testing.T) {
	for _, tc := range []struct{ api, want string }{
		{"50.0", "06:00:00"}, {"51.0", "06:00:00"},
		{"52.0", "06:00:00"}, {"53.0", "06:00:00"}, {"54.0", "00:00:00"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(`
Datetime dt = Datetime.newInstanceGmt(2022, 6, 16, 6, 45, 0);
Date day = Date.valueOf(dt);
return 'date=' + day;`, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.EnableTestContext()
			got, err := machine.callMethod(Method{
				Name: "DateProbe.read", ClassName: "DateProbe", IsStatic: true,
				APIVersion: tc.api, SourceContextBound: true, Program: program,
			}, nil, &Result{})
			if err != nil || got.Text != "date=2022-06-16 "+tc.want {
				t.Fatalf("Date.valueOf(Datetime) rendered %q, error %v", got.Text, err)
			}
		})
	}
}
