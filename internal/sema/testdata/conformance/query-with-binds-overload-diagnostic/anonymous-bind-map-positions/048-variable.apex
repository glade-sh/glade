Integer amount=7; List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account WHERE Name = :needle', new Map<String,Object>{'needle'=>amount});
