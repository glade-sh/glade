@IsTest private class PartnerEdits { @IsTest static void updates() {
Account first = new Account(Name='Before');
Account second = new Account(Name='Other');
insert new List<Account>{first,second};
Account untouched = [SELECT Id, IsPartner FROM Account WHERE Id=:first.Id];
Account edited = [SELECT Id, IsPartner FROM Account WHERE Id=:second.Id];
update new List<Account>{new Account(Id=first.Id,IsPartner=true),new Account(Id=second.Id,IsPartner=true)};
untouched.Name = 'After';
edited.IsPartner = false;
edited.Name = 'Changed';
List<Database.SaveResult> results = Database.update(new List<Account>{untouched,edited},false);
Account a = [SELECT Name, IsPartner FROM Account WHERE Id=:first.Id];
Account b = [SELECT Name, IsPartner FROM Account WHERE Id=:second.Id];
System.assert(false,results[0].isSuccess()+'|'+a.Name+'|'+a.IsPartner+'|'+results[1].isSuccess()+'|'+b.Name+'|'+b.IsPartner);
} }
