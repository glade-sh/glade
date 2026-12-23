@IsTest private class N1StName {
    @IsTest static void observe() {
        if (N1StH.absent()) System.assert(false, 'OBS|absent');
        Account a = N1StH.parent();
        List<SObject> rows = new List<SObject>{N1StH.row(a.Id, 'one'), N1StH.row(a.Id, 'two')};
        insert rows;
        SObject third = N1StH.row(a.Id, 'three'); insert third;
        Set<Id> ids = new Set<Id>{rows[0].Id, rows[1].Id, third.Id};
        for (SObject r : Database.query('SELECT Id, Name, Payload FROM ExtlRecShrStagedRecord WHERE Id IN :ids ORDER BY Id')) {
            String n = String.valueOf(r.get('Name'));
            N1StH.out.add(String.valueOf(r.get('Payload')) + ' len=' + n.length() + ' chars=' + n.split('').size() + ' [' + String.join(n.split(''), ' ') + ']');
        }
        List<SObject> byName = Database.query('SELECT Payload FROM ExtlRecShrStagedRecord WHERE Id IN :ids ORDER BY Name');
        List<String> order = new List<String>(); for (SObject r : byName) order.add(String.valueOf(r.get('Payload')));
        N1StH.out.add('byName ' + String.join(order, ','));
        String first = String.valueOf(Database.query('SELECT Name FROM ExtlRecShrStagedRecord WHERE Id IN :ids ORDER BY Id LIMIT 1')[0].get('Name'));
        N1StH.out.add('whereName ' + Database.query('SELECT Id FROM ExtlRecShrStagedRecord WHERE Name = :first').size());
        Schema.DescribeFieldResult f = Schema.getGlobalDescribe().get(N1StH.T).getDescribe().fields.getMap().get('Name').getDescribe();
        N1StH.out.add('auto=' + f.isAutoNumber() + ' create=' + f.isCreateable() + ' len=' + f.getLength() + ' default=' + f.isDefaultedOnCreate());
        N1StH.done();
    }
}
