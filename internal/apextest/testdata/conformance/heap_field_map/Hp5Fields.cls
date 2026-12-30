@IsTest private class Hp5Fields {
    static void out(Integer before, Integer after, Map<String, Schema.SObjectField> m) { Integer k = 0; for (String q : m.keySet()) k += q.length(); System.assert(false, 'H|' + before + '|' + after + '|' + m.size() + '|' + k); }
    @IsTest static void account() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = Account.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void contact() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = Contact.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void user() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = User.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void task() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = Task.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void groupMember() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = GroupMember.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void twice() { Integer b = Limits.getHeapSize(); Map<String, Schema.SObjectField> m = Account.SObjectType.getDescribe().fields.getMap(); Map<String, Schema.SObjectField> o = Account.SObjectType.getDescribe().fields.getMap(); Integer a = Limits.getHeapSize(); out(b, a, m); }
    @IsTest static void names() { List<String> k = new List<String>(Account.SObjectType.getDescribe().fields.getMap().keySet()); k.sort(); System.assert(false, 'H|' + k.size() + '|' + String.join(k, ',')); }
}
