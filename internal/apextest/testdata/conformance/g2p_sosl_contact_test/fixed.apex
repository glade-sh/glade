Account parent = new Account(Name='Copper Wren');
insert parent;
Contact row = new Contact(LastName='RindleMoth', AccountId=parent.Id);
insert row;
Test.setFixedSearchResults(new List<Id>{row.Id});
List<List<SObject>> groups = [FIND 'RindleMoth' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];
String observed = 'groups=' + groups.size() + ';rows=' + groups[0].size();
