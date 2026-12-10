@IsTest
private class TypedCsvTransformTest {
    @IsTest
    static void transformsCsvToTypedContacts() {
        String csv = 'given,family,email\nRiley,"Fields, Jr.",riley@example.invalid\nAvery,Woods,';
        for (DataWeave.Script transform : new List<DataWeave.Script>{
            new DataWeaveScriptResource.contactsFromCsv(),
            DataWeave.Script.createScript('contactsFromCsv')
        }) {
            DataWeave.Result result = transform.execute(new Map<String, Object>{'rows' => csv});
            List<Contact> rows = (List<Contact>) result.getValue();
            Assert.areEqual(2, rows.size());
            Assert.areEqual('Riley', rows[0].FirstName);
            Assert.areEqual('Fields, Jr.', rows[0].LastName);
            Assert.areEqual('riley@example.invalid', rows[0].Email);
            Assert.areEqual('Avery', rows[1].FirstName);
            Assert.isNull(rows[1].Email);
            Assert.areEqual(
                '(Contact:{FirstName=Riley, LastName=Fields, Jr., Email=riley@example.invalid}, Contact:{FirstName=Avery, LastName=Woods, Email=null})',
                result.getValueAsString()
            );
        }

        DataWeave.Script parser = DataWeave.Script.createScript('incrementJsonNumber');
        DataWeave.Result parsed = parser.execute(new Map<String, Object>{'payload' => '{"value":6}'});
        Assert.areEqual('7', parsed.getValue());
        Assert.areEqual('7', parsed.getValueAsString());
        try {
            parser.execute(new Map<String, Object>{'payload' => '{"value":'});
            Assert.fail('Expected invalid JSON to raise DataWeaveScriptException');
        } catch (Exception error) {
            Assert.areEqual('System.DataWeaveScriptException', error.getTypeName());
        }
    }
}
