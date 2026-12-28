List<String> answers = new List<String>();
for (String path : new List<String>{
    'ReferenceRecord.StartTime FROM TimeSheetEntry',
    'TimeSheetEntry.ReferenceRecord.StartTime FROM TimeSheetEntry',
    'e.ReferenceRecord.StartTime FROM TimeSheetEntry e',
    'TimeSheetEntry.ReferenceRecord.Id FROM TimeSheetEntry',
    'TimeSheetEntry.ReferenceRecord.Name FROM TimeSheetEntry',
    'Task.What.Industry FROM Task', 't.What.Industry FROM Task t',
    'Task.What.Name FROM Task', 't.What.Name FROM Task t',
    'Account.Owner.Name FROM Account',
    'TYPEOF What WHEN Account THEN Industry END FROM Task'
}) {
    try {
        Database.query('SELECT ' + path + ' WHERE Id = null');
        answers.add('ok');
    } catch (Exception e) {
        answers.add(e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
    }
}
System.debug('OBS|' + String.join(answers, ' / '));
