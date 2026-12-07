package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowVersionCatalogLinksDefinition(t *testing.T) {
	org := testDataOrg()
	org.Metadata.Flows = []storage.FlowRule{{Name: "SignalRoute", Active: true, SourceStatus: "Active", APIVersion: "62.0"}}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymous(`
FlowDefinitionView definition=[SELECT ActiveVersionId FROM FlowDefinitionView WHERE ApiName='SignalRoute'];
Id active=definition.ActiveVersionId;
FlowVersionView version=[SELECT DurableId FROM FlowVersionView WHERE DurableId=:active];
System.assertNotEquals(null,version.DurableId);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestFlowCatalogPreservesExistingDefinitionAndVersionIDs(t *testing.T) {
	org := testDataOrg()
	org.Metadata.Flows = []storage.FlowRule{{Name: "Zeta", Active: true, ProcessType: "AutoLaunchedFlow"}}
	account := org.Objects["Account"]
	account.Definition.FlowRules = []storage.FlowRule{
		{Name: "Alpha", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeSave"},
	}
	org.Objects["Account"] = account
	runFlowCatalogQuery(t, &org, "62.0", `
String savedDefinition = '3FD000000000001GAA';
Id savedVersion = '3FV000000000001GAA';
FlowDefinitionView definition = [SELECT ApiName, ActiveVersionId FROM FlowDefinitionView WHERE DurableId = :savedDefinition];
FlowVersionView version = [SELECT Label, FlowDefinitionViewId FROM FlowVersionView WHERE DurableId = :savedVersion];
FlowDefinitionView alpha = [SELECT DurableId, ActiveVersionId FROM FlowDefinitionView WHERE ApiName = 'Alpha'];
System.assertEquals('Zeta', definition.ApiName);
System.assertEquals('Zeta', version.Label);
System.assertEquals(savedVersion, definition.ActiveVersionId);
System.assertEquals(savedDefinition, String.valueOf(version.FlowDefinitionViewId));
System.assertNotEquals(savedDefinition, alpha.DurableId);
System.assertNotEquals(savedVersion, alpha.ActiveVersionId);
`)
}

func TestFlowCatalogKeepsSameNamedRecordFlowLinksStable(t *testing.T) {
	org := testDataOrg()
	for _, objectName := range []string{"Account", "Contact"} {
		object := org.Objects[objectName]
		object.Definition.FlowRules = []storage.FlowRule{{
			Name: "SharedRecordFlow", Label: objectName + " flow", Active: true,
			ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeSave",
			Variables: []storage.FlowVariable{{Name: objectName + "Input", DataType: "Boolean", IsInput: true}},
		}}
		org.Objects[objectName] = object
	}
	runFlowCatalogQuery(t, &org, "62.0", `
List<FlowDefinitionView> definitions = [SELECT DurableId, Label, ActiveVersionId FROM FlowDefinitionView
    WHERE ApiName = 'SharedRecordFlow' ORDER BY DurableId];
System.assertEquals(2, definitions.size());
System.assertEquals('Account flow', definitions[0].Label);
System.assertEquals('Contact flow', definitions[1].Label);
Id accountVersion = definitions[0].ActiveVersionId;
Id contactVersion = definitions[1].ActiveVersionId;
System.assertNotEquals(accountVersion, contactVersion);
for (Integer i = 0; i < 20; i++) {
    FlowVersionView account = [SELECT Label, FlowDefinitionViewId FROM FlowVersionView WHERE DurableId = :accountVersion];
    FlowVersionView contact = [SELECT Label, FlowDefinitionViewId FROM FlowVersionView WHERE DurableId = :contactVersion];
    FlowVariableView input = [SELECT ApiName FROM FlowVariableView WHERE FlowVersionViewId = :accountVersion];
    System.assertEquals('Account flow', account.Label);
    System.assertEquals('Contact flow', contact.Label);
    System.assertEquals(definitions[0].DurableId, String.valueOf(account.FlowDefinitionViewId));
    System.assertEquals(definitions[1].DurableId, String.valueOf(contact.FlowDefinitionViewId));
    System.assertEquals('AccountInput', input.ApiName);
}
`)
}

func TestFlowCatalogExcludesRecordAfterDelete(t *testing.T) {
	for _, api := range []string{"62.0", "65.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			account := org.Objects["Account"]
			account.Definition.FlowRules = []storage.FlowRule{
				{Name: "CatalogAfterDelete", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordAfterDelete"},
				{Name: "CatalogBeforeSave", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeSave"},
			}
			org.Objects["Account"] = account
			runFlowCatalogQuery(t, &org, api, `
List<FlowDefinitionView> rows = [SELECT ApiName, TriggerType FROM FlowDefinitionView
    WHERE ApiName IN ('CatalogAfterDelete', 'CatalogBeforeSave') AND IsActive = true];
System.assertEquals(1, rows.size());
System.assertEquals('CatalogBeforeSave', rows[0].ApiName);
System.assertEquals('RecordBeforeSave', rows[0].TriggerType);
`)
		})
	}
}

func TestFlowCatalogExcludesPrivateRecordFlowVariables(t *testing.T) {
	for _, api := range []string{"62.0", "65.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			account := org.Objects["Account"]
			account.Definition.FlowRules = []storage.FlowRule{{
				Name: "QuietCatalogRecordFlow", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeSave",
				Variables: []storage.FlowVariable{
					{Name: "PrivateValue", DataType: "Boolean"},
					{Name: "InputValue", DataType: "Boolean", IsInput: true},
					{Name: "OutputValue", DataType: "Boolean", IsOutput: true},
				},
			}}
			org.Objects["Account"] = account
			runFlowCatalogQuery(t, &org, api, `
FlowDefinitionView definition = [SELECT ActiveVersionId FROM FlowDefinitionView WHERE ApiName = 'QuietCatalogRecordFlow' AND IsActive = true];
Id versionId = definition.ActiveVersionId;
List<FlowVariableView> rows = [SELECT ApiName, IsInput, IsOutput FROM FlowVariableView WHERE FlowVersionViewId = :versionId ORDER BY ApiName];
System.assertEquals(2, rows.size());
System.assertEquals('InputValue', rows[0].ApiName);
System.assertEquals(true, rows[0].IsInput);
System.assertEquals(false, rows[0].IsOutput);
System.assertEquals('OutputValue', rows[1].ApiName);
System.assertEquals(false, rows[1].IsInput);
System.assertEquals(true, rows[1].IsOutput);
`)
		})
	}
}

func TestFlowCatalogRecordIDsResolveSObjectTypes(t *testing.T) {
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "QuietCatalogRecordFlow", Active: true, ProcessType: "AutoLaunchedFlow", TriggerType: "RecordBeforeSave",
		Variables: []storage.FlowVariable{{Name: "ReviewInput", DataType: "Boolean", IsInput: true}},
	}}
	org.Objects["Account"] = account
	runFlowCatalogQuery(t, &org, "62.0", `
FlowDefinitionView definition = [SELECT Id, ActiveVersionId FROM FlowDefinitionView
    WHERE ApiName = 'QuietCatalogRecordFlow' AND IsActive = true];
Id activeVersionId = definition.ActiveVersionId;
FlowVersionView version = [SELECT Id, FlowDefinitionViewId FROM FlowVersionView WHERE DurableId = :activeVersionId];
FlowVariableView variable = [SELECT Id, FlowVersionViewId FROM FlowVariableView WHERE FlowVersionViewId = :activeVersionId];
System.assertEquals(FlowDefinitionView.SObjectType, definition.Id.getSObjectType());
System.assertEquals(FlowVersionView.SObjectType, version.Id.getSObjectType());
System.assertEquals(FlowVariableView.SObjectType, variable.Id.getSObjectType());
System.assertEquals('3dd', String.valueOf(definition.Id).substring(0, 3));
System.assertEquals('3vd', String.valueOf(version.Id).substring(0, 3));
System.assertEquals('3ad', String.valueOf(variable.Id).substring(0, 3));
System.assertEquals(definition.Id, version.FlowDefinitionViewId);
System.assertEquals(version.Id, variable.FlowVersionViewId);
`)
}

func runFlowCatalogQuery(t *testing.T, org *storage.OrgState, api, source string) {
	t.Helper()
	org.APIVersion = api
	machine := New(nil)
	machine.SetOrg(org)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
