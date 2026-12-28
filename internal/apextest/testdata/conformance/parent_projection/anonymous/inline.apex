List<String> answers = new List<String>();
for (String field : new List<String>{'What.Type', 'What.Name', 'What.Industry', 'Who.LastName', 'Owner.Name', 'CreatedBy.Name', 'TYPEOF What WHEN Account THEN Industry END'}) {
    try {
        List<SObject> rows = Database.query('SELECT ' + field + ' FROM Task WHERE Id = null');
        answers.add(field + ' ok');
    } catch (Exception e) {
        answers.add(field + ' ' + e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
