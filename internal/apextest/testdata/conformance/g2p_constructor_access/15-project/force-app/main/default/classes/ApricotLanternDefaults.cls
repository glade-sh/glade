public inherited sharing class ApricotLanternDefaults {
    public static void run(Id accountId) {
        for (Boolean finance : new List<Boolean>{false, true}) {
            for (Boolean mixed : new List<Boolean>{false, true}) {
                for (String operation : new List<String>{
                    'statement-default', 'statement-user', 'statement-system',
                    'database-default-all', 'database-user-all', 'database-system-all',
                    'database-default-partial', 'database-user-partial', 'database-system-partial'
                }) {
                    String label = 'saved|' + (finance ? 'FinanceTransaction' : 'Order')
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

    public static List<SObject> makeRows(Id accountId, Boolean finance, Boolean mixed) {
        Contact contact = new Contact(LastName = 'Apricot Lantern Contact');
        if (finance) {
            FinanceTransaction loaded = (FinanceTransaction)FinanceTransaction.SObjectType.newSObject(null, true);
            Datetime effective = System.now();
            loaded.ReferenceEntityType = 'Other';
            loaded.TotalAmountWithTax = 1;
            loaded.TransactionDate = effective;
            loaded.EffectiveDate = effective;
            if (mixed) return new List<SObject>{contact, loaded};
            return new List<FinanceTransaction>{new FinanceTransaction(ReferenceEntityType = 'Other',
                TotalAmountWithTax = 1, TransactionDate = effective, EffectiveDate = effective), loaded};
        }
        Order loaded = (Order)Order.SObjectType.newSObject(null, true);
        loaded.AccountId = accountId;
        loaded.EffectiveDate = Date.today();
        loaded.Status = 'Draft';
        if (mixed) return new List<SObject>{contact, loaded};
        return new List<Order>{
            new Order(AccountId = accountId, EffectiveDate = Date.today(), Status = 'Draft'), loaded
        };
    }

    public static void reportResults(String label, List<Database.SaveResult> results) {
        if (results == null) {
            System.debug('R5G2|15|' + label + '|all-succeeded');
            return;
        }
        for (Integer position = 0; position < results.size(); position++) {
            Database.SaveResult result = results[position];
            if (result.isSuccess()) System.debug('R5G2|15|' + label + '|' + position + '|success');
            for (Database.Error error : result.getErrors()) {
                System.debug('R5G2|15|' + label + '|' + position + '|' + error.getStatusCode()
                    + '|' + JSON.serialize(error.getFields()) + '|' + error.getMessage());
            }
        }
    }

    public static void reportDmlException(String label, DmlException error) {
        System.debug('R5G2|15|' + label + '|dml-count=' + error.getNumDml());
        for (Integer i = 0; i < error.getNumDml(); i++) {
            System.debug('R5G2|15|' + label + '|' + error.getDmlIndex(i) + '|' + error.getDmlStatusCode(i)
                + '|' + JSON.serialize(error.getDmlFieldNames(i)) + '|' + error.getDmlMessage(i));
        }
    }
}
