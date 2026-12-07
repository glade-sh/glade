package vm

import "testing"

func TestMissingFlowActionErrorJSON(t *testing.T) {
	program, err := CompileAnonymous(`
Invocable.Action action = Invocable.Action.createCustomAction('flow', 'AbsentFlow');
Invocable.Action.Result result = action.invoke()[0];
System.assertEquals(false, result.isSuccess());
System.assertEquals('[{"message":"Action name not found: AbsentFlow","code":"MISSING_RECORD"}]',
    JSON.serialize(result.getErrors()));
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(program, nil); err != nil {
		t.Fatal(err)
	}
}
