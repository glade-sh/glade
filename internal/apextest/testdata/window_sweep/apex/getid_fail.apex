String longName = 'x'.repeat(300);
List<Database.SaveResult> save = Database.insert(new List<Account>{new Account(Name = longName)}, false);
String failedInsert = save.get(0).getId() == null ? 'null' : 'id';
Account a = new Account(Name = 'glade-swp-getid');
insert a;
a.Name = longName;
List<Database.SaveResult> up = Database.update(new List<Account>{a}, false);
String failedUpdate = up.get(0).getId() == null ? 'null' : 'id';
observed = 'GETID_SWP|insert=' + failedInsert + '|update=' + failedUpdate;
