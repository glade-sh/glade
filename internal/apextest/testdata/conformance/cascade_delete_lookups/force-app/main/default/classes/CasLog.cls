public class CasLog {
    public static Boolean logging = false;
    public static List<String> lines = new List<String>();
    public static Map<Id, String> names = new Map<Id, String>();
    static final Map<String, List<String>> LOOKUPS = new Map<String, List<String>>{ 'CasA__c' => new List<String>{ 'Parent__c', 'ToA__c', 'ToB__c', 'ToC__c', 'ToG__c' }, 'CasB__c' => new List<String>{ 'Parent__c', 'ToA__c', 'ToB__c', 'ToC__c', 'ToG__c' }, 'CasC__c' => new List<String>{ 'Parent__c', 'ToA__c', 'ToB__c', 'ToC__c' }, 'CasG__c' => new List<String>{ 'A__c', 'ToA__c', 'ToB__c', 'ToG__c' }, 'CasR__c' => new List<String>{ 'Parent__c', 'OnlyA__c' }, 'CasOut__c' => new List<String>{ 'ToA__c', 'ToParent__c' } };
    static String shown(SObject row, String name) {
        List<String> parts = new List<String>();
        for (String f : LOOKUPS.get(name)) { if (row.get(f) != null) { parts.add(f.removeEnd('__c') + '=' + names.get((Id) row.get(f))); } }
        return (String) row.get('Name') + '(' + String.join(parts, ' ') + ')';
    }
    // Every row of the objects, deleted ones with a cross before the name.
    public static String state(String objects) {
        List<String> parts = new List<String>();
        for (String name : objects.split(' ')) {
            for (SObject row : Database.query('SELECT Name, IsDeleted, ' + String.join(LOOKUPS.get(name), ', ') + ' FROM ' + name + ' ORDER BY Name ALL ROWS')) { parts.add(((Boolean) row.get('IsDeleted') ? 'x ' : '') + shown(row, name)); }
        }
        return String.join(parts, ', ');
    }
    public static void event(String name, String kind, List<SObject> before, List<SObject> after) {
        if (!logging) { return; }
        List<String> parts = new List<String>();
        for (SObject row : before == null ? after : before) { parts.add(LOOKUPS.containsKey(name) ? shown(row, name) : (String) row.get('Name')); }
        lines.add(kind + ' ' + name.removeEnd('__c') + ' ' + String.join(parts, ' ') + ' sees ' + state('CasA__c CasB__c'));
    }
}
