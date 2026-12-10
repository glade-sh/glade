S060Prefix.seed('JX', false);
Id parentId = S060Prefix.parent;
S060Prefix.results.put('literal_account', S060Prefix.sequence([SELECT Id, Name FROM Account WHERE Name LIKE 'JX%'], ''));
S060Prefix.results.put('literal_contacts', S060Prefix.sequence([SELECT Id,(SELECT Id, LastName FROM Contacts WHERE LastName LIKE 'JX%') FROM Account WHERE Id = :parentId], 'Contacts'));
String pattern = 'JX%';
S060Prefix.results.put('bound_account', S060Prefix.sequence([SELECT Id, Name FROM Account WHERE Name LIKE :pattern], ''));
S060Prefix.results.put('bound_contacts', S060Prefix.sequence([SELECT Id,(SELECT Id, LastName FROM Contacts WHERE LastName LIKE :pattern) FROM Account WHERE Id = :parentId], 'Contacts'));
List<List<String>> cells = new List<List<String>>{
    new List<String>{'control_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', ''},
    new List<String>{'control_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', ''},
    new List<String>{'empty_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', ''},
    new List<String>{'empty_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', ''}
};
for (List<String> row : cells) {
    String relation = row[2];
    for (String order : new List<String>{'default', 'id', 'field'}) {
        String sortClause = order == 'id' ? ' ORDER BY Id' : (order == 'field' ? ' ORDER BY '+(relation=='' ? 'Name' : 'LastName DESC')+', Id' : '');
        String q = row[1]+sortClause+row[3];
        if (relation == 'Contacts') q='SELECT Id, ('+q+') FROM Account WHERE Id=:parentId';
        try {
            List<SObject> observed = Database.query(q+row[4]);
            S060Prefix.results.put(row[0]+'/'+order, S060Prefix.sequence(observed, relation));
        } catch (Exception e) { S060Prefix.results.put(row[0]+'/'+order, e.getTypeName()+': '+e.getMessage()); }
    }
}
System.debug('OUT:' + JSON.serialize(S060Prefix.results));
