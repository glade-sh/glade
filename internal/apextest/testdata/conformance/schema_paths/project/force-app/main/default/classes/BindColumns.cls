public class BindColumns {
    public static String read() {
        List<String> answers = new List<String>();
        for (String selection : new List<String>{
            'ReferenceRecord.StartTime FROM TimeSheetEntry',
            'TimeSheetEntry.ReferenceRecord.StartTime FROM TimeSheetEntry',
            'ReferenceRecord.Name FROM TimeSheetEntry',
            'What.Industry FROM Task',
            'What.Name FROM Task',
            '(SELECT What.Industry FROM Tasks) FROM Account',
            'TYPEOF What WHEN Account THEN Industry END FROM Task'
        }) {
            try {
                Database.queryWithBinds('SELECT Id, ' + selection, new Map<String,Object>(), AccessLevel.SYSTEM_MODE);
                answers.add('ok');
            } catch (Exception e) {
                answers.add(e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
            }
        }
        return String.join(answers, ' / ');
    }
}
