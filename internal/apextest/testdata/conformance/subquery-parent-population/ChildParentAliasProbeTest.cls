@IsTest private class ChildParentAliasProbeTest {
    @IsTest static void mixed() {
        Account parent = new Account(Name='Child parent projection probe');
        insert parent;
        insert new Opportunity(Name='Projection probe', AccountId=parent.Id, StageName='Prospecting', CloseDate=Date.today());
        Id parentId = parent.Id;
        Account found = Database.query('SELECT Id,(SELECT Id, toLabel(StageName) aCcOuNtId FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE');
        Map<String,Object> populated = found.Opportunities[0].getPopulatedFieldsAsMap();
        System.debug('PROJECTION_PROBE_RESULT|' + (parentId == populated.get('AccountId')) + '|' + (populated.get('aCcOuNtId') == 'Prospecting') + '|' + populated.size());
        Opportunity child = found.Opportunities[0];
        List<Object> expectedOrder = new List<Object>{parentId, child.Id, 'Prospecting'};
        System.assertEquals(expectedOrder, populated.values());
        for (Integer i = 0; i < 128; i++) {
            populated = child.getPopulatedFieldsAsMap();
            System.assertEquals(3, populated.size());
            System.assert(populated.containsKey('aCcOuNtId'));
            System.assert(populated.containsKey('AccountId'));
            System.assertEquals('Prospecting', populated.get('aCcOuNtId'));
            System.assertEquals(parentId, populated.get('AccountId'));
            System.assertEquals(expectedOrder, populated.values());
        }
    }
}
