List<String> answers = new List<String>();
for (String column : new List<String>{'What.Industry', 'What.Name'}) {
    String q = 'SELECT Id, ' + column + ' FROM Task WHERE Subject = :subject';
    String subject = 'control';
    Map<String,Object> binds = new Map<String,Object>{'subject' => subject};
    for (Integer route = 0; route < 4; route++) {
        try {
            if (route == 0) Database.getCursor(q);
            if (route == 1) Database.getCursorWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
            if (route == 2) Database.getPaginationCursor(q);
            if (route == 3) Database.getPaginationCursorWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
            answers.add('ok');
        } catch (Exception e) {
            answers.add(e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
        }
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
