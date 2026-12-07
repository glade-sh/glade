List<Account> rows = Database.queryWithBinds(
    'SELECT Id FROM Account WHERE Name = :name',
    new Map<String, Object>{'name' => 'glade-qwb'},
    AccessLevel.USER_MODE);
observed = 'QWB_OK|user|ROWS=' + rows.size();
