Account record = new Account(Name='Gate row lookup control');
insert record;
System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Id = :record.Id]);
