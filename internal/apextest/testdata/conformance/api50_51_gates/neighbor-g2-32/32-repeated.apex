String decoy = 'FIELDS(ALL)';
List<Account> rows = [SELECT fIeLdS(STANDARD), FIELDS(CUSTOM) FROM Account
    WHERE Name = 'FIELDS(CUSTOM)' LIMIT 1];
