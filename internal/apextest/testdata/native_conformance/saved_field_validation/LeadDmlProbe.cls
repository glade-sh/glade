@IsTest
private class LeadDmlProbe {
    @IsTest static void mixedRows() {
        Lead rejected = new Lead(LastName = 'Rejected', Company = 'sample');
        Database.SaveResult partial = Database.insert(rejected, false);
        System.assertEquals(false, partial.isSuccess());
        List<Database.Error> errors = partial.getErrors();
        System.assertEquals(2, errors.size());
        System.assertEquals(new Set<String>{'Last name rejected', 'Company rejected'},
            new Set<String>{errors[0].getMessage(), errors[1].getMessage()});

        try {
            insert new List<Lead>{
                rejected,
                new Lead(LastName = 'Accepted', Company = 'sample'),
                new Lead(LastName = 'Rejected', Company = 'sample')
            };
            System.assert(false, 'Expected atomic failure');
        } catch (DmlException e) {
            System.assertEquals(2, e.getNumDml());
            for (Integer i = 0; i < 2; i++) {
                System.assertEquals(2 * i, e.getDmlIndex(i));
                System.assertEquals(errors[0].getMessage(), e.getDmlMessage(i));
                System.assertEquals(errors[0].getFields(), e.getDmlFieldNames(i));
                System.assertEquals(errors[0].getStatusCode(), e.getDmlType(i));
            }
        }
    }

    @IsTest static void validInsert() {
        Lead row = new Lead(LastName = 'Accepted', Company = 'sample');
        insert row;
        System.assertNotEquals(null, row.Id);
    }
}
