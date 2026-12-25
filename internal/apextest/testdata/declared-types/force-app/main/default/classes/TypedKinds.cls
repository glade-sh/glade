public virtual class TypedKinds {
    public static List<Account> kept = new List<Account>();
    public Account held;
    public SObject wide { get; set; }
    public Map<String, List<Account>> named = new Map<String, List<Account>>();
    public static String told(Object given) { return 'Object'; }
    public static String told(SObject given) { return 'SObject'; }
    public static String told(Account given) { return 'Account'; }
    public static String told(List<SObject> given) { return 'records'; }
    public static String told(List<Account> given) { return 'accounts'; }
    public static String told(Integer given) { return 'Integer'; }
    public static String told(Long given) { return 'Long'; }
    public static String told(Decimal given) { return 'Decimal'; }
    public static String told(String given) { return 'String'; }
    public static String told(Id given) { return 'Id'; }
    public static String told(Set<Id> given) { return 'ids'; }
    public static String told(Map<Id, SObject> given) { return 'byId'; }
    public Account give(SObject from1) { return (Account) from1; }
    public enum Tone { LOUD, SOFT }
    public virtual class Part { public TypedKinds owner; public List<Part> parts = new List<Part>(); public Id key; }
    public class SubPart extends Part { public Integer count; }
    public void values(Account a, SObject s, List<Account> accounts, List<SObject> records, Object any, Map<Id, Account> byId) {
        told(a); told(s); told(any); told(null); told((SObject) a); told((Object) accounts); told((List<SObject>) accounts);
        told(a.clone()); told(s.clone()); told(a.clone(false, true)); told(accounts.clone()); told(accounts.deepClone());
        told(accounts[0]); told(records[0]); told(accounts.get(0)); told(records.get(0)); told(kept[0]); told(this.held); told(wide);
        List<SObject> widened = accounts; told(widened); told(widened[0]); told(widened.get(0));
        for (SObject each : accounts) { told(each); }
        for (Account each : accounts) { told(each); }
        for (Account each : [SELECT Id, Name FROM Account]) { told(each); told(each.Name); }
        told([SELECT Id FROM Account]); told([SELECT COUNT() FROM Account]); told([SELECT Id FROM Account LIMIT 1].size());
        told(Database.query('SELECT Id FROM Account')); told(Database.countQuery('SELECT COUNT() FROM Account'));
        told(named.get('a')); told(named.get('a')[0]); told(named.values()); told(named.values()[0]); told(byId); told(byId.get(a.Id)); told(byId.values()); told(byId.keySet());
        told(new Map<Id, Account>(accounts)); told(new List<Account>(accounts)); told(new Account(Name = 'a')); told(new Account[]{ a });
        told(Trigger.new); told(Trigger.newMap); told(Trigger.old);
    }
    public void fields(Contact c, SObject s) {
        told(c.AccountId); told(c.Account); told(c.Account.Name); told(c.LastName); told(c.Id); told(c.Account.Id); told(c.CreatedDate);
        told(s.get('Name')); told(s.getSObject('Account')); told(s.getSObjects('Contacts')); told(s.Id); told(s.getSObjectType());
        told(c.getSObjectType()); told(c.get('Name')); told(c.Account.Contacts);
    }
    public void calls(SubPart p, Part q, TypedKinds t) {
        told(p.count); told(p.key); told(q.owner.held); told(t.give(held)); told(this.give(held).Name); told(p.parts[0].key); told(q.parts.size());
        told(JSON.serialize(q)); told(JSON.deserialize('{}', Part.class)); told(JSON.deserializeUntyped('{}'));
        told(String.valueOf(1)); told(Integer.valueOf('1')); told(Math.max(1, 2)); told(UserInfo.getUserId()); told(System.now()); told(Date.today());
        told('a'.split(',')); told('a'.length()); told('a' + 1); told(1 + 1L); told(1 + 1.0); told(1.5); told(1L); told(-1);
        Integer n = 1; Decimal d = 1; Long l = 1; told(n + l); told(n * d); told(n++); told(true ? n : l); told(true ? held : wide);
        told(Account.SObjectType); told(Schema.SObjectType.Account); told(Account.Name); told(Account.SObjectType.getDescribe()); told(Account.Name.getDescribe());
        told(Schema.Account.SObjectType); told(Schema.Account.Name); told(Typed__c.SObjectType); told(Schema.Typed__c.SObjectType); told(Typed__c.Up__c); told(Schema.Typed__c.Up__c);
        told(Schema.SObjectType.Typed__c); told(Typed__c.Up__c.getDescribe()); told(TypedKinds.kept); told(TypedKinds.Tone.LOUD); told(Tone.LOUD); told(TypedKinds.Part.class); told(LoggingLevel.ERROR); told(System.LoggingLevel.ERROR);
        told(new TypedKinds.Part()); told(new Part().key); told(System.JSON.serialize(q)); told(System.String.valueOf(1)); told(System.Database.query('SELECT Id FROM Account')); told(Tone.values()); told(Tone.LOUD.name());
        Typed__c row = new Typed__c(); told(row); told(row.Up__c); told(row.Up__r); told(row.Up__r.Name); told((SObject) row); told(row.clone()); told(new Schema.Account()); Schema.Account spelled = held; told(spelled); told(spelled.Name);
        told(Schema.getGlobalDescribe().get('Account')); told(TypedKinds.class); told(Type.forName('TypedKinds'));
        try { n++; } catch (DmlException e) { told(e.getMessage()); told(e.getDmlId(0)); told(e); }
    }
}
