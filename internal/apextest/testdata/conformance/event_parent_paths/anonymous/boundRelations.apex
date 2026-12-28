List<String> answers = new List<String>();
for (String field : new List<String>{'Industry','Name'}) {
    String query = 'SELECT Event.What.'+field+' FROM EventRelation WHERE Id = null';
    try {
        Database.queryWithBinds(query,new Map<String,Object>(),AccessLevel.USER_MODE);
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName()+' '+e.getMessage().substringBefore('. If'));
    }
    try {
        Database.getQueryLocator(query);
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName()+' '+e.getMessage().substringBefore('. If'));
    }
}
System.debug('OBS|'+String.join(answers,' / '));
