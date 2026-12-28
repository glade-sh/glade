public class Bx {
    public class BoomException extends Exception {}
    public static List<String> events = new List<String>();
    public static List<String> out = new List<String>();
    public static Boolean off = true;
    public static Set<String> badB = new Set<String>(), badA = new Set<String>(), boomB = new Set<String>(), boomA = new Set<String>();
    static String label(SObject r) {
        if (r.getSObjectType() == AccountContactRelation.SObjectType) return [SELECT LastName FROM Contact WHERE Id = :(Id) r.get('ContactId')].LastName;
        return (String) r.get(r.getSObjectType() == Contact.SObjectType ? 'LastName' : 'Name');
    }
    public static void run(String o) {
        if (off) return;
        List<SObject> rows = Trigger.isDelete ? Trigger.old : Trigger.new;
        List<String> names = new List<String>();
        for (SObject r : rows) names.add(label(r));
        events.add(o + (Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N') + '[' + String.join(names, ' ') + ']');
        for (Integer i = 0; i < rows.size(); i++) {
            if ((Trigger.isBefore ? boomB : boomA).contains(names[i])) throw new BoomException(names[i]);
            if ((Trigger.isBefore ? badB : badA).contains(names[i])) rows[i].addError('no ' + names[i]);
        }
    }
    static String result(Object o) {
        Boolean ok; List<Database.Error> errors; String made = '';
        if (o instanceof Database.UpsertResult) { Database.UpsertResult u = (Database.UpsertResult) o; ok = u.isSuccess(); errors = u.getErrors(); if (ok && u.isCreated()) made = ' new'; }
        else if (o instanceof Database.SaveResult) { Database.SaveResult s = (Database.SaveResult) o; ok = s.isSuccess(); errors = s.getErrors(); }
        else { Database.DeleteResult d = (Database.DeleteResult) o; ok = d.isSuccess(); errors = d.getErrors(); }
        if (ok) return 'ok' + made;
        return String.valueOf(errors[0].getStatusCode()) + ' ' + errors[0].getMessage().left(30).replace('\n', ' ');
    }
    public static String failure(Exception e) {
        if (e instanceof DmlException) {
            List<String> rows = new List<String>();
            for (Integer i = 0; i < e.getNumDml(); i++) rows.add(e.getDmlIndex(i) + ':' + e.getDmlStatusCode(i));
            return ' ! ' + String.join(rows, ' ') + ' ' + e.getMessage().left(40);
        }
        return ' !! ' + e.getTypeName() + ' ' + e.getMessage().left(60);
    }
    public static void step(String tag, String op, List<SObject> l, Boolean all) {
        System.Savepoint sp = Database.setSavepoint();
        events.clear(); off = false; String r = '';
        try {
            List<Object> res = new List<Object>();
            if (op == 'insert') res.addAll((List<Object>) Database.insert(l, all));
            else if (op == 'update') res.addAll((List<Object>) Database.update(l, all));
            else if (op == 'delete') res.addAll((List<Object>) Database.delete(l, all));
            List<String> texts = new List<String>();
            for (Object o : res) texts.add(result(o));
            r = ' = ' + String.join(texts, ', ');
        } catch (Exception e) { r = failure(e); }
        off = true; Database.rollback(sp);
        out.add(tag + ' ' + op + (all ? '' : ' part') + ': ' + String.join(events, ' ') + r);
    }
    public static void clearBad() { badB.clear(); badA.clear(); boomB.clear(); boomA.clear(); }
    public static void done() { System.assert(false, '\n' + String.join(out, '\n')); }
}
