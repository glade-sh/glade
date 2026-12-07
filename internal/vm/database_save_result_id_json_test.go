package vm

import "testing"

func TestDatabaseSaveResultIDInUntypedJSON(t *testing.T) {
	for _, api := range []string{"55.0", "57.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
Account row = new Account(Name='Synthetic result');
Database.SaveResult saved = Database.insert(row, false);
System.assert(saved.isSuccess());
Map<String,Object> payload = new Map<String,Object>{'resultId' => saved.getId()};
Map<String,Object> parsed = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(payload));
String resultId = (String)parsed.get('resultId');
System.assertEquals(18, resultId.length(), 'serialized result ID length');
System.assert(resultId.equals(String.valueOf(row.Id)), 'result ID must identify the saved row');
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
