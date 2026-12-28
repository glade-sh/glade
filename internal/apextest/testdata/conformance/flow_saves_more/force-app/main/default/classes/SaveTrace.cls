public without sharing class SaveTrace {
    public static String events;
    public static Boolean refuse = false;
    public static String observe(String op, Integer n, Boolean reject) {
        String name = op + (n == 1 ? 'One' : 'Many');
        String marker = name + n + reject;
        List<Account> rows = new List<Account>();
        for (Integer i=0; i<n; i++) rows.add(new Account(Name=marker));
        if (op != 'Create') insert rows;
        if (op == 'Update') for (Account row : rows) row.Description = 'edited';
        Map<String,Object> inputs = new Map<String,Object>();
        if (n == 1) inputs.put('chosen',rows[0]);
        else inputs.put('chosen',rows);
        events = '';
        refuse = reject;
        Integer statements = Limits.getDmlStatements();
        Integer writes = Limits.getDmlRows();
        String result = 'done';
        try {
            Flow.Interview.createInterview(name,inputs).start();
        } catch (Exception ex) {
            result = ex.getTypeName();
        }
        refuse = false;
        String limitsUsed = ' dml ' + (Limits.getDmlStatements()-statements) + ' rows ' + (Limits.getDmlRows()-writes);
        List<Account> remaining = [SELECT Description FROM Account WHERE Name=:marker];
        return '\n' + marker + ': ' + result + events + limitsUsed + ' left ' + remaining.size() +
            (remaining.isEmpty() ? '' : ' field ' + remaining[0].Description);
    }
}
