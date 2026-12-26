public class AskErrors {
    public static String form;
    public static String thrown;
    public static void inTrigger() {
        thrown = 'nothing thrown';
        try {
            if (form == 'record') { Ask.givenRecord.addError('x'); }
            if (form == 'field') { Ask.givenRecord.Name.addError('x'); }
            if (form == 'fieldName') { Ask.givenRecord.addError('Site', 'x'); }
            if (form == 'messageRecord') { Ask.givenRecord.addError(Ask.word); }
            if (form == 'message') { Ask.given.addError(Ask.word); }
            if (form == 'messageField') { Ask.given.Name.addError(Ask.word); }
        } catch (Exception e) {
            thrown = Ask.said(e);
        }
    }
    public static String saved(String which) {
        form = which;
        Database.SaveResult s = Database.insert(new Account(Name = 'in a trigger'), false);
        String r = thrown + ', saved ' + s.isSuccess();
        for (Database.Error e : s.getErrors()) {
            r += ' ' + e.getStatusCode() + ' ' + e.getMessage() + ' ' + e.getFields();
        }
        return r;
    }
}
