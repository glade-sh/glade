package vm

import "testing"

// Pin GMT Date string conversion and the pre-60 rollback boundary.
func TestReviewUncapturedDateAndRollbackFallback(t *testing.T) {
	for _, tc := range []struct{ name, api, source string }{
		{"date", "52.0", `Datetime dt=Datetime.newInstanceGMT(2022,6,15,23,45,0); System.assertEquals('2022-06-15', String.valueOf(Date.valueOf(dt)));`},
		{"rollback", "58.0", `Savepoint sp=Database.setSavepoint(); insert new Account(Name='Fallback'); Database.rollback(sp); String observed=''; try { HttpRequest req=new HttpRequest(); req.setEndpoint('https://native.invalid'); req.setMethod('GET'); new Http().send(req); } catch (Exception e) { observed=e.getMessage(); } System.assertEquals('You have uncommitted work pending. Please commit or rollback before calling out', observed);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			machine.EnableTestContext()
			machine.testContext.HTTPMock = Object("SyntheticResponse")
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReviewVersionedQuoteAndFailedUpdateNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api, source string
	}{
		{"quote49", "49.0", `System.assertEquals('its {0}', String.format('it\'s {0}', new List<Object>{'X'}));`},
		{"quote51", "51.0", `System.assertEquals('it\'s X', String.format('it\'s {0}', new List<Object>{'X'}));`},
		{"update51", "51.0", `Account a = new Account(Name='probe'); insert a; a.Name = 'x'.repeat(300); Database.SaveResult[] r = Database.update(new List<Account>{a}, false); System.assertEquals(false, r[0].isSuccess()); System.assertEquals(null, r[0].getId());`},
		{"update53", "53.0", `Account a = new Account(Name='probe'); insert a; a.Name = 'x'.repeat(300); Database.SaveResult[] r = Database.update(new List<Account>{a}, false); System.assertEquals(false, r[0].isSuccess()); System.assertEquals(a.Id, r[0].getId());`},
	} {
		for _, testRoute := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{false: "/anonymous", true: "/istest"}[testRoute], func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: tc.api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				org := testDataOrg()
				name := org.Objects["Account"].Definition.Fields["Name"]
				name.Length = 255
				org.Objects["Account"].Definition.Fields["Name"] = name
				machine.SetOrg(&org)
				if testRoute {
					machine.EnableTestContext()
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
