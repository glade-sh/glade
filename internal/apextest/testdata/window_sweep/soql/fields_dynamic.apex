List<Account> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
observed = 'FIELDS_OK|ROWS=' + rows.size();
