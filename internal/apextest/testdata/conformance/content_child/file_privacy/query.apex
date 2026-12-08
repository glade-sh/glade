System.debug('G5=parent:' + Database.countQuery('SELECT COUNT() FROM Account WHERE Id = :parentId', AccessLevel.USER_MODE));
List<String> found = new List<String>();
for (SObject hit : Database.query('SELECT Title FROM ContentDocument WHERE Id IN :documentIds ORDER BY Title', AccessLevel.USER_MODE)) {
    found.add((String)hit.get('Title'));
}
System.debug('G5=files:' + JSON.serialize(found));
