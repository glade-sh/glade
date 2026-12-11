List<SObject> records = new List<SObject>{new Account(Name='Gate synchronous control')};
Integer statements = Limits.getDmlStatements();
Integer rows = Limits.getDmlRows();
Database.SaveResult[] results = Database.insert(records, false);
System.assertEquals(true, results[0].isSuccess());
System.assertEquals(1, Limits.getDmlStatements() - statements);
System.assertEquals(1, Limits.getDmlRows() - rows);
