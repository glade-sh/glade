List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account WHERE Name = :needle', new Map<String,Object>{'needle'=>'Alpha','other'=>'Beta'});
