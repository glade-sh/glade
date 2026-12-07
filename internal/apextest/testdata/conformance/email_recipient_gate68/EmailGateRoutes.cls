public class EmailGateRoutes {
    public static String triggered;
    private static String outcome(Database.SaveResult row) {
        if (row.isSuccess()) return 'ok';
        Database.Error problem = row.getErrors()[0];
        return String.valueOf(problem.getStatusCode()) + '/' + String.join(problem.getFields(), ',');
    }
    private static EmailMessage message() {
        return new EmailMessage(Subject='Gate', FromAddress='sender@example.invalid', Status='3');
    }
    public static Map<String,String> observe() {
        Map<String,String> rows = new Map<String,String>();
        Contact one = new Contact(LastName='One'), two = new Contact(LastName='Two');
        insert new Contact[]{one,two};
        Case former = new Case(Subject='Former', Origin='Phone', Status='New');
        insert former;
        delete former;
        for (String shape : new String[]{'empty','ids','strings','multiple','wrongParent','deletedParent','missingParent','oversize','null','omitted'}) {
            EmailMessage msg = message();
            if (shape == 'ids') msg.ToIds = new Id[]{one.Id};
            else if (shape == 'multiple') msg.ToIds = new String[]{String.valueOf(one.Id),String.valueOf(two.Id)};
            else if (shape == 'strings') msg.ToIds = new List<String>{String.valueOf(one.Id)};
            else if (shape == 'null') msg.ToIds = null;
            else if (shape != 'omitted') msg.ToIds = new List<String>();
            if (shape == 'wrongParent') msg.ParentId = one.Id;
            if (shape == 'deletedParent') msg.ParentId = former.Id;
            if (shape == 'missingParent') msg.ParentId = '500000000000001';
            if (shape == 'oversize') msg.Subject = 'x'.repeat(3001);
            rows.put(shape,outcome(Database.insert(msg,false)));
        }
        EmailMessage bad = message(), good = message();
        bad.ToIds = new List<String>{String.valueOf(one.Id)};
        try { insert bad; rows.put('statement','ok'); }
        catch (DmlException e) { rows.put('statement',String.valueOf(e.getDmlStatusCode(0))); }
        try { Database.insert(bad,true); rows.put('all','ok'); }
        catch (DmlException e) { rows.put('all',String.valueOf(e.getDmlStatusCode(0))); }
        List<Database.SaveResult> mixed = Database.insert(new EmailMessage[]{bad,good}, false);
        rows.put('list',outcome(mixed[0]) + ',' + outcome(mixed[1]));
        Database.UpsertResult saved = Database.upsert(bad, false);
        rows.put('upsert',saved.isSuccess() ? 'ok' : String.valueOf(saved.getErrors()[0].getStatusCode()));
        insert new Account(Name='Email gate probe');
        rows.put('trigger',triggered);
        return rows;
    }
}
