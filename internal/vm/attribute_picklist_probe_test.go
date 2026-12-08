package vm

import (
	"fmt"
	"testing"
)

func TestAttributePicklistProbeDML(t *testing.T) {
	const source = `
AttributePicklist choices = new AttributePicklist(Name='Probe choices', Code='ProbeChoices');
insert choices;
List<Database.SaveResult> results = Database.insert(new List<AttributeDefinition>{
    new AttributeDefinition(Name='Probe Number', Label='Probe Number', DeveloperName='ProbeNumber',
        IsActive=true, DataType='Number', PicklistId=choices.Id),
    new AttributeDefinition(Name='Probe Picklist', Label='Probe Picklist', DeveloperName='ProbePicklist',
        IsActive=true, DataType='Picklist', PicklistId=null)
}, false);
List<String> messages = new List<String>{'Select a picklist only if you selected the picklist data type.', 'Select a picklist.'};
for (Integer i = 0; i < results.size(); i++) {
    System.assertEquals(false, results[i].isSuccess());
    System.assertEquals(1, results[i].getErrors().size());
    Database.Error failure = results[i].getErrors()[0];
    System.assertEquals(StatusCode.INVALID_INPUT, failure.getStatusCode());
    System.assertEquals(new List<String>{'PicklistId'}, failure.getFields());
    System.assertEquals(messages[i], failure.getMessage());
}
`
	for api := 57; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			runFinanceOrderProbe(t, api, source)
		})
	}
}
