Savepoint baseline = Database.setSavepoint();
Account account = new Account(Name = 'Apricot Lantern', Description = 'R5G2-15 Apt');
insert account;
ApricotLanternDefaults.run(account.Id);
Database.rollback(baseline);
