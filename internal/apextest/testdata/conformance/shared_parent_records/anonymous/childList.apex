Account parent = ShrRun.stored();
Account found = [SELECT Id, Name, (SELECT Id, Account.Name FROM Contacts ORDER BY LastName) FROM Account WHERE Id = :parent.Id];
System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(found.Contacts[0], found.Contacts[1]) + '');
