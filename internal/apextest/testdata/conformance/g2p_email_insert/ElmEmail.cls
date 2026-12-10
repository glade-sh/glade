public class ElmEmail {
    private static EmailMessage message(String label, List<String> recipients) {
        EmailMessage m = new EmailMessage(Subject='Elm-'+label,
            FromAddress='sender@example.invalid', Status='3');
        m.ToIds = recipients;
        return m;
    }
    private static String recipient() {
        String suffix = String.valueOf(Crypto.getRandomInteger());
        Contact c = new Contact(LastName='Elm Recipient '+suffix,Email='recipient'+suffix+'@example.invalid');
        insert c;
        return String.valueOf(c.Id);
    }
    private static Object details(DmlException e) {
        List<Object> errors = new List<Object>();
        for (Integer i=0; i<e.getNumDml(); i++) {
            errors.add(new Map<String,Object>{'index'=>e.getDmlIndex(i),
                'code'=>String.valueOf(e.getDmlStatusCode(i)),'message'=>e.getDmlMessage(i),
                'fields'=>e.getDmlFieldNames(i)});
        }
        return errors;
    }
    public static Object single() {
        EmailMessage m = message('single',new List<String>{recipient()});
        try {
            insert m;
            return 'inserted';
        } catch (DmlException e) {
            return details(e);
        }
    }
    public static Object mixed() {
        String valid = recipient();
        Case incident = new Case(Subject='Elm Recipient Case',Status='New',Origin='Phone');
        insert incident;
        EmailMessage positive = message('positive',null);
        positive.ParentId = incident.Id;
        insert positive;
        Map<String,Object> result = new Map<String,Object>();
        for (String mode : new List<String>{'null','duplicate','invalid','combined'}) {
            try {
                List<EmailMessage> messages = new List<EmailMessage>{message(mode+'-control',null)};
                if (mode == 'null' || mode == 'combined') {
                    messages.add(message(mode+'-null',new List<String>{null}));
                }
                if (mode == 'duplicate' || mode == 'combined') {
                    messages.add(message(mode+'-duplicate',new List<String>{valid,valid}));
                }
                if (mode == 'invalid' || mode == 'combined') {
                    messages.add(message(mode+'-invalid',new List<String>{'invalid'}));
                }
                for (EmailMessage row : messages) row.ParentId = incident.Id;
                insert messages;
                result.put(mode,'inserted');
            } catch (DmlException e) {
                result.put(mode,details(e));
            } catch (Exception e) {
                result.put(mode,e.getTypeName()+':'+e.getMessage());
            }
            String key = 'Elm-'+mode+'-%';
            result.put(mode+'_persisted',[SELECT count() FROM EmailMessage WHERE Subject LIKE :key]);
        }
        return result;
    }
}
