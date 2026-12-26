// Reads and writes through a parent that the record may not have.
public class MisRun {
    public static final List<String> OPS = new List<String>{ 'read', 'read, safe', 'read the Id', 'read two up', 'read the parent', 'getSObject', 'get through', 'method through', 'write', 'write two up', 'write, value noted', 'write null', 'plus', 'plus, value noted', 'increment', 'put through', 'put through, value noted', 'write through getSObject', 'parent assigned', 'parent assigned, then write', 'parent set to null, then write', 'putSObject, then write', 'list element', 'map value', 'through a static' };
    static String trail;
    static Account held;
    static String noted() {
        trail += ' value ran';
        return 'x';
    }
    public static String op(String what, Account a) {
        String r = 'done';
        trail = '';
        try {
            if (what == 'read') {
                r = 'got ' + a.Parent.Name;
            } else if (what == 'read, safe') {
                r = 'got ' + a.Parent?.Name;
            } else if (what == 'read the Id') {
                r = 'got ' + (a.Parent.Id == null ? 'null' : 'an Id');
            } else if (what == 'read two up') {
                r = 'got ' + a.Parent.Parent.Name;
            } else if (what == 'read the parent') {
                r = 'got ' + (a.Parent == null ? 'null' : 'a record');
            } else if (what == 'getSObject') {
                r = 'got ' + (a.getSObject('Parent') == null ? 'null' : 'a record');
            } else if (what == 'get through') {
                r = 'got ' + a.Parent.get('Name');
            } else if (what == 'method through') {
                r = 'got ' + a.Parent.getSObjectType();
            } else if (what == 'write') {
                a.Parent.Name = 'x';
            } else if (what == 'write two up') {
                a.Parent.Parent.Name = 'x';
            } else if (what == 'write, value noted') {
                a.Parent.Name = noted();
            } else if (what == 'write null') {
                a.Parent.Name = null;
            } else if (what == 'plus') {
                a.Parent.Name += 'x';
            } else if (what == 'plus, value noted') {
                a.Parent.Name += noted();
            } else if (what == 'increment') {
                a.Parent.NumberOfEmployees++;
            } else if (what == 'put through') {
                a.Parent.put('Name', 'x');
            } else if (what == 'put through, value noted') {
                a.Parent.put('Name', noted());
            } else if (what == 'write through getSObject') {
                ((Account) a.getSObject('Parent')).Name = 'x';
            } else if (what == 'parent assigned') {
                a.Parent = new Account(Name = 'new');
            } else if (what == 'parent assigned, then write') {
                a.Parent = new Account(Name = 'new');
                a.Parent.Name = 'x';
            } else if (what == 'parent set to null, then write') {
                a.Parent = null;
                a.Parent.Name = 'x';
            } else if (what == 'putSObject, then write') {
                a.putSObject('Parent', new Account(Name = 'new'));
                a.Parent.Name = 'x';
            } else if (what == 'list element') {
                List<Account> all = new List<Account>{ a };
                all[0].Parent.Name = 'x';
            } else if (what == 'map value') {
                Map<String, Account> all = new Map<String, Account>{ 'a' => a };
                all.get('a').Parent.Name = 'x';
            } else if (what == 'through a static') {
                held = a;
                held.Parent.Name = noted();
            }
        } catch (Exception e) {
            r = e.getTypeName() + ' ' + e.getMessage();
        }
        return r + trail + ' | ' + state(a);
    }
    // what the record has afterwards
    static String state(Account a) {
        Map<String, Object> fields = a.getPopulatedFieldsAsMap();
        Account p = (Account) fields.get('Parent');
        return 'ParentId ' + (fields.get('ParentId') == null ? 'no' : 'yes') + ', parent ' + (fields.containsKey('Parent') ? (p == null ? 'null' : 'with ' + p.getPopulatedFieldsAsMap().get('Name')) : 'no');
    }
}
