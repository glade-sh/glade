List<Account> rows = [SELECT Id,
    (SELECT FiElDs(CUSTOM) FROM Contacts LIMIT 1)
    FROM Account LIMIT 1];
