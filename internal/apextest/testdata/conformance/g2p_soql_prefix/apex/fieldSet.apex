S060Prefix.seed('JX', false);
Id parentId = S060Prefix.parent;
List<List<String>> cells = new List<List<String>>{
    new List<String>{'all', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 200', ''},
    new List<String>{'middle', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 3 OFFSET 1', ''},
    new List<String>{'absent', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JY%\'', '', ' LIMIT 1', ''}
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
