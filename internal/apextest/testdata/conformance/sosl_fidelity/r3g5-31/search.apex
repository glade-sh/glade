List<List<SObject>> groups = [FIND 'Lornwick*' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];
List<List<SObject>> absent = [FIND 'KestryNoMatch' IN ALL FIELDS RETURNING Contact(Id, Account.Name)];
String observed = 'groups=' + groups.size() + ';rows=' + groups[0].size() + ';absent=' + absent[0].size();
if (!groups[0].isEmpty()) observed += ';parent=' + ((Contact) groups[0][0]).Account.Name;
