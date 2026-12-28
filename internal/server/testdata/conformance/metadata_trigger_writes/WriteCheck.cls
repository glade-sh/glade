@IsTest private class WriteCheck { @IsTest static void checkRows() {
Account a = new Account(Name='Allowed');
insert a;
Account first = [SELECT Description,AccountNumber FROM Account WHERE Id=:a.Id];
System.assertEquals('created',first.Description);
System.assertEquals(null,first.AccountNumber);
a.Name = 'Edited';
update a;
Account second = [SELECT Description,AccountNumber FROM Account WHERE Id=:a.Id];
System.assertEquals('changed',second.Description);
System.assertEquals(null,second.AccountNumber);
} }
