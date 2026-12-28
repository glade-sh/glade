public with sharing class ChildColumns {
    public static String read() {
        List<String> answers = new List<String>();
        for (String projection : new List<String>{
            'ReferenceRecord.StartTime FROM TimeSheetEntries) FROM TimeSheet',
            'ReferenceRecord.Name FROM TimeSheetEntries) FROM TimeSheet',
            'Id FROM TimeSheetEntries) FROM TimeSheet',
            'What.Industry FROM Tasks) FROM Account',
            'What.Name FROM Tasks) FROM Account',
            'LastName FROM Contacts) FROM Account',
            'TYPEOF What WHEN Account THEN Industry END FROM Tasks) FROM Account'
        }) {
            try {
                Database.query('SELECT Id,(SELECT ' + projection);
                answers.add('ok');
            } catch (Exception e) {
                answers.add(e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
            }
        }
        return String.join(answers, ' / ');
    }
}
