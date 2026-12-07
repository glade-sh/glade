insert new Account(Name = 'glade-ccy-neg', AnnualRevenue = -400);
List<Account> rows = Database.query('SELECT Id FROM Account WHERE Name = \'glade-ccy-neg\' AND AnnualRevenue < USD-500');
observed = 'CCY_OBS|negative_literal|ROWS=' + rows.size();
