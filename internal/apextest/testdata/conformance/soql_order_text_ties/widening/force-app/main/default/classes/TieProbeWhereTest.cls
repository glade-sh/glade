@IsTest private class TieProbeWhereTest {
    @IsTest static void reversedInList() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        List<Id> fwd = new List<Id>(ids);
        List<Id> rev = new List<Id>();
        for (Integer i = fwd.size() - 1; i >= 0; i--) rev.add(fwd[i]);
        String out = 'asc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :rev ORDER BY Name])
            + ' desc=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :rev ORDER BY Name DESC]);
        TieProbeKit.check('reversedInList', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', out);
    }
    @IsTest static void parentIdInList() {
        Account parent = new Account(Name = 'Parent');
        insert parent;
        List<String> v = TieProbeKit.names(12);
        List<Contact> rows = new List<Contact>();
        for (Integer i = 0; i < v.size(); i++) rows.add(new Contact(LastName = v[i], AccountId = parent.Id));
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) TieProbeKit.tag.put(rows[i].Id, v[i] + '#' + (i + 1));
        Set<Id> parents = new Set<Id>{parent.Id};
        String out = 'asc=' + TieProbeKit.join([SELECT Id FROM Contact WHERE Account.Id IN :parents ORDER BY LastName])
            + ' desc=' + TieProbeKit.join([SELECT Id FROM Contact WHERE Account.Id IN :parents ORDER BY LastName DESC]);
        TieProbeKit.check('parentIdInList', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', out);
    }
}
