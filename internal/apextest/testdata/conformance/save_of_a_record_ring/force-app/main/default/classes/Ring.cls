public class Ring {
    public static Account a1;
    public static Account a2;
    public static Account a3;
    public static RingItem__c i1;
    public static RingItem__c i2;
    public static String act;
    public static String seen = '';
    public static void stored() {
        a1 = new Account(Name = 'one');
        a2 = new Account(Name = 'two');
        insert a1;
        insert a2;
    }
    public static void two() {
        stored();
        a1.Parent = a2;
        a2.Parent = a1;
    }
    public static void three() {
        stored();
        a3 = new Account(Name = 'three');
        insert a3;
        a1.Parent = a2;
        a2.Parent = a3;
        a3.Parent = a1;
    }
    public static void items() {
        i1 = new RingItem__c(Name = 'one', Key__c = 'k1');
        i2 = new RingItem__c(Name = 'two', Key__c = 'k2');
        insert i1;
        insert i2;
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + plain(e.getMessage());
    }
    public static String errors(List<Object> results) {
        String out = '';
        for (Object result : results) {
            List<Database.Error> errors = result instanceof Database.SaveResult ? ((Database.SaveResult) result).getErrors() : result instanceof Database.UpsertResult ? ((Database.UpsertResult) result).getErrors() : ((Database.DeleteResult) result).getErrors();
            out += errors.isEmpty() ? 'ok; ' : plain(errors[0].getStatusCode() + ' ' + errors[0].getMessage() + ' ' + errors[0].getFields()) + '; ';
        }
        return out.trim();
    }
    // every Id in a text becomes the name of its record
    public static String plain(String text) {
        for (Account a : [SELECT Id, Name FROM Account ALL ROWS]) {
            text = text.replace(a.Id, a.Name).replace(String.valueOf(a.Id).left(15), a.Name);
        }
        for (RingItem__c a : [SELECT Id, Name FROM RingItem__c ALL ROWS]) {
            text = text.replace(a.Id, a.Name).replace(String.valueOf(a.Id).left(15), a.Name);
        }
        return text;
    }
    public static String database() {
        String out = '';
        for (Account a : [SELECT Name, Parent.Name FROM Account WHERE Name IN ('one', 'two', 'three', 'refused') ORDER BY Name, CreatedDate, Id]) {
            out += a.Name + ' to ' + a.Parent.Name + ', ';
        }
        return out.removeEnd(', ');
    }
    public static String itemsStored() {
        String out = '';
        for (RingItem__c a : [SELECT Name, Up__r.Name FROM RingItem__c ORDER BY Name, CreatedDate, Id]) {
            out += a.Name + ' to ' + a.Up__r.Name + ', ';
        }
        return out.removeEnd(', ');
    }
    public static String memory(Account a) {
        if (a == null) {
            return 'none';
        }
        List<String> fields = new List<String>(a.getPopulatedFieldsAsMap().keySet());
        fields.sort();
        return 'Id ' + (a.Id != null) + ', ParentId ' + plain('' + a.ParentId) + ', Parent ' + (a.Parent == null ? 'null' : a.Parent.Name) + ', ' + String.join(fields, ' ');
    }
    public static void done(String result, Account a) {
        System.assert(false, 'ROWS\nresult: ' + result + '\nstored: ' + database() + '\nin memory: ' + memory(a) + '\ntrigger: ' + seen);
    }
}
