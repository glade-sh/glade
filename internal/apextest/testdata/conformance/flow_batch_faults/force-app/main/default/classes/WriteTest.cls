@IsTest private class WriteTest {
    static void save(String prefix, Integer size, Boolean partial) {
        List<Account> rows = new List<Account>();
        for (Integer i=0; i<size; i++) rows.add(new Account(Name=prefix+i));
        if (partial) rows[1].Name = 'selfSkip';
        Integer q = Limits.getQueries(), d = Limits.getDmlStatements(), w = Limits.getDmlRows();
        Database.insert(rows, !partial);
        String result = 'queries ' + (Limits.getQueries()-q) + ' dml ' + (Limits.getDmlStatements()-d) + ' rows ' + (Limits.getDmlRows()-w);
        Integer saved = 0;
        for (Account a : [SELECT Description, Site FROM Account]) {
            if (a.Description == 'first' && a.Site == 'second') saved++;
        }
        System.assert(false, 'ROWS\nresult: '+result+WriteLog.events+' saved '+saved);
    }
    @IsTest static void control() { save('other', 3, false); }
    @IsTest static void one() { save('self', 1, false); }
    @IsTest static void few() { save('self', 2, false); }
    @IsTest static void many() { save('self', 201, false); }
    @IsTest static void retry() { save('self', 3, true); }
}
