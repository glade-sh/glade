public class HandleColumns {
    public static String read() {
        List<String> answers = new List<String>();
        for (String column : new List<String>{'What.Industry', 'What.Name'}) {
            String q = 'SELECT Id, ' + column + ' FROM Task WHERE Subject = :subject';
            Map<String,Object> binds = new Map<String,Object>{'subject' => 'control'};
            for (Integer route = 0; route < 3; route++) {
                try {
                    if (route == 0) Database.getQueryLocatorWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
                    if (route == 1) Database.getCursorWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
                    if (route == 2) Database.getPaginationCursorWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
                    answers.add('ok');
                } catch (Exception e) {
                    answers.add(e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
                }
            }
        }
        return String.join(answers, ' / ');
    }
}
