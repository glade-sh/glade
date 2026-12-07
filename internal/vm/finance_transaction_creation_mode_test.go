package vm

import "testing"

func TestFinanceTransactionCreationModeDescribe(t *testing.T) {
	const source = `
Schema.SObjectField token = Schema.SObjectType.FinanceTransaction.fields.getMap().get('CreationMode');
System.assertNotEquals(null, token, 'Missing FinanceTransaction.CreationMode');
Schema.DescribeFieldResult field = token.getDescribe();
System.assertEquals(Schema.DisplayType.Picklist, field.getType());
System.assert(field.isRestrictedPicklist());
System.assertEquals(false, field.isNillable());
System.assertEquals(false, field.isCreateable());
System.assertEquals(false, field.isUpdateable());
List<String> values = new List<String>();
for (Schema.PicklistEntry entry : field.getPicklistValues()) {
    System.assert(entry.isActive());
    values.add(entry.getValue());
}
System.assertEquals(new List<String>{'Salesforce', 'External'}, values);
`
	for api := 50; api <= 68; api++ {
		runPaymentProbe(t, api, false, source)
		runPaymentProbe(t, api, true, source)
	}
}
