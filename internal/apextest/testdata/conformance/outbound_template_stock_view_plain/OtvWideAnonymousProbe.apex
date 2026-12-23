String base = 'SELECT Id FROM OutboundEngagementTmplView';
String out;
try {
    List<SObject> rows = Database.query(base);
    Id firstId = (Id) rows[0].get('Id');
    List<Id> twoIds = new List<Id>{ (Id) rows[0].get('Id'), (Id) rows[1].get('Id') };
    out = 'rows:' + rows.size() + '|eq:' + Database.query(base + ' WHERE Id = :firstId').size()
        + '|in:' + Database.query(base + ' WHERE Id IN :twoIds').size()
        + '|ne:' + Database.query(base + ' WHERE Id != :firstId LIMIT 1').size();
} catch (Exception e) {
    out = e.getTypeName();
}
String cnt;
try { cnt = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView'); } catch (Exception e) { cnt = e.getTypeName(); }
System.debug('OBS ' + out + '|' + cnt);
