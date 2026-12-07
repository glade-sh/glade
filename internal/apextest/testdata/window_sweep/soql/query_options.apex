insert new Account(Name = 'glade-explicit-namespace');
Database.QueryOptions options = Database.QueryOptions.builder().withExplicitNamespace(true).build();
Integer rows = Database.countQueryWithBinds(
    'SELECT COUNT() FROM Account WHERE Name = :name SET OPTIONS :options',
    new Map<String,Object>{'name' => 'glade-explicit-namespace', 'options' => options},
    AccessLevel.SYSTEM_MODE
);
observed = 'OPTIONS_OK|ROWS=' + rows;
