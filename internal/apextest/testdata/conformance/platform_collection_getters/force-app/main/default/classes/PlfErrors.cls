public class PlfErrors {
    public static String run() { List<String> t = new List<String>(); Database.SaveResult r = Database.insert(new Account(), false); t.add('errors=' + (r.getErrors().size())); List<Database.Error> e1 = r.getErrors(); e1.clear(); t.add('afterClear=' + (r.getErrors().size())); r = Database.insert(new Account(), false); List<String> f = r.getErrors()[0].getFields(); t.add('fields=' + (f.size())); f.clear(); t.add('fieldsAfterClear=' + (r.getErrors()[0].getFields().size())); return String.join(t, ' '); }
}
