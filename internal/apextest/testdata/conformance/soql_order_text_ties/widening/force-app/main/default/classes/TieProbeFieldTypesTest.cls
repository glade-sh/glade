@IsTest private class TieProbeFieldTypesTest {
    static Set<Id> contacts(List<String> v, String field) {
        List<Contact> rows = new List<Contact>();
        for (Integer i = 0; i < v.size(); i++) {
            Contact c = new Contact(LastName = (field == 'LastName' ? v[i] : 'Tie c' + i));
            if (field == 'Email' && v[i] != null) c.Email = v[i] + '@t.io';
            if (field == 'Phone') c.Phone = v[i];
            rows.add(c);
        }
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) TieProbeKit.tag.put(rows[i].Id, (v[i] == null ? 'null' : v[i]) + '#' + (i + 1));
        return new Map<Id, Contact>(rows).keySet();
    }
    static Set<Id> accounts(List<String> v, String field) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < v.size(); i++) {
            Account a = new Account(Name = 'Ft ' + i);
            if (field == 'Website') a.Website = v[i] + '.io';
            if (field == 'BillingStreet') a.BillingStreet = v[i];
            rows.add(a);
        }
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) TieProbeKit.tag.put(rows[i].Id, v[i] + '#' + (i + 1));
        return new Map<Id, Account>(rows).keySet();
    }
    static String both(String obj, String field, Set<Id> ids) {
        String b = 'SELECT Id FROM ' + obj + ' WHERE Id IN :ids ORDER BY ' + field;
        return 'asc=' + TieProbeKit.run(b, ids) + ' desc=' + TieProbeKit.run(b + ' DESC', ids);
    }
    @IsTest static void emailField() {
        TieProbeKit.check('emailField', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', both('Contact', 'Email', contacts(TieProbeKit.names(12), 'Email')));
    }
    @IsTest static void phoneField() {
        TieProbeKit.check('phoneField', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', both('Contact', 'Phone', contacts(TieProbeKit.names(12), 'Phone')));
    }
    @IsTest static void urlField() {
        TieProbeKit.check('urlField', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', both('Account', 'Website', accounts(TieProbeKit.names(12), 'Website')));
    }
    @IsTest static void textAreaField() {
        TieProbeKit.check('textAreaField', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', both('Account', 'BillingStreet', accounts(TieProbeKit.names(12), 'BillingStreet')));
    }
    @IsTest static void otherObjectName() {
        TieProbeKit.check('otherObjectName', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', both('Contact', 'LastName', contacts(TieProbeKit.names(12), 'LastName')));
    }
    @IsTest static void emailNullAndOmitted() {
        List<String> v = TieProbeKit.withNulls(12);
        Set<Id> ids = contacts(v, 'Email');
        List<Contact> rows = [SELECT Id FROM Contact WHERE Id IN :ids ORDER BY Id];
        rows[6].Email = null;
        update rows[6];
        TieProbeKit.check('emailNullAndOmitted', 'asc=null#2|null#7|null#10|Q#12|Q#4|r#9|R#6|r#1|s#11|s#3|S#8|sS#5 desc=null#2|null#7|null#10|sS#5|s#11|s#3|S#8|r#1|R#6|r#9|Q#4|Q#12', both('Contact', 'Email', ids));
    }
}
