Map<String,Object> bindings = new Map<String,Object>();
bindings.put('needle', 'Orchid Anvil');
List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{'wrapped'=>Database.queryWithBinds('SELECT Id FROM Contact', bindings), 'spare'=>1}, AccessLevel.SYSTEM_MODE);
