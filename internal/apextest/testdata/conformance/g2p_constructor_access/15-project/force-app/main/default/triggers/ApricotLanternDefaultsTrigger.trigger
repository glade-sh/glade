trigger ApricotLanternDefaultsTrigger on Account (after insert) {
    for (Account account : Trigger.new) {
        if (account.Description != 'R5G2-15 Apt') continue;
        Id accountId = account.Id;
        for (Boolean finance : new List<Boolean>{false, true}) {
            for (Boolean mixed : new List<Boolean>{false, true}) {
                for (String operation : new List<String>{
                    'statement-default', 'statement-user', 'statement-system',
                    'database-default-all', 'database-user-all', 'database-system-all',
                    'database-default-partial', 'database-user-partial', 'database-system-partial'
                }) {
                    String label = 'trigger|' + (finance ? 'FinanceTransaction' : 'Order')
                        + '|' + (mixed ? 'mixed' : 'typed') + '|' + operation;
                    List<SObject> rows = ApricotLanternDefaults.makeRows(accountId, finance, mixed);
                    try {
                        List<Database.SaveResult> results;
                        if (operation == 'statement-default') insert rows;
                        else if (operation == 'statement-user') insert as user rows;
                        else if (operation == 'statement-system') insert as system rows;
                        else if (operation == 'database-default-all') results = Database.insert(rows, true);
                        else if (operation == 'database-user-all') results = Database.insert(rows, true, AccessLevel.USER_MODE);
                        else if (operation == 'database-system-all') results = Database.insert(rows, true, AccessLevel.SYSTEM_MODE);
                        else if (operation == 'database-default-partial') results = Database.insert(rows, false);
                        else if (operation == 'database-user-partial') results = Database.insert(rows, false, AccessLevel.USER_MODE);
                        else results = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
                        ApricotLanternDefaults.reportResults(label, results);
                    } catch (DmlException error) {
                        ApricotLanternDefaults.reportDmlException(label, error);
                    } catch (Exception error) {
                        System.debug('R5G2|15|' + label + '|exception|' + error.getTypeName() + '|' + error.getMessage());
                    }
                }
            }
        }
    }
}
