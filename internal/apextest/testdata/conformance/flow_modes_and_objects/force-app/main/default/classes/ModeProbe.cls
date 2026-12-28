public without sharing class ModeProbe {
    public static String events = '';
    public static Boolean reject = false;
    public static String start(String name) {
        Integer stmts = Limits.getDmlStatements();
        Integer rows = Limits.getDmlRows();
        String outcome = 'done';
        try {
            if (name.startsWith('Record')) {
                insert new Contact(LastName=name);
            } else if (name == 'SharedCaller') {
                SharedCaller.start();
            } else {
                Flow.Interview.createInterview(name, new Map<String,Object>()).start();
            }
        } catch (Exception e) {
            outcome = e.getTypeName();
        }
        return outcome + ' events ' + events + ' statements ' + (Limits.getDmlStatements()-stmts) +
            ' rows ' + (Limits.getDmlRows()-rows);
    }
}
