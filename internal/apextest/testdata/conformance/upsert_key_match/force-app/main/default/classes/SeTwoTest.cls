@IsTest private class SeTwoTest {
    static void go(String f, List<String> v, Boolean atomic) {
        SeKey__c a = new SeKey__c(Name = 'stored', Note__c = 'old'); a.put(f, 'abc'); insert a; List<SeKey__c> l = new List<SeKey__c>(); for (String s : v) { SeKey__c x = new SeKey__c(Name = 'sent', Note__c = 'new'); x.put(f, s); l.add(x); }
        SeState.log.clear(); List<String> o = new List<String>(); Schema.SObjectField k = SeKey__c.SObjectType.getDescribe().fields.getMap().get(f);
        try { for (Database.UpsertResult r : Database.upsert(l, k, atomic)) o.add(r.isSuccess() ? (r.isCreated() ? 'created' : 'updated') + (r.getId() == a.Id ? ' the stored one' : '') : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields()); } catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) o.add('caught index ' + e.getDmlIndex(i) + ' ' + e.getDmlType(i).name() + ' {' + e.getDmlMessage(i) + '} ' + e.getDmlFieldNames(i)); }
        String s = ''; for (SeKey__c z : [SELECT Name, Note__c, KeyI__c, KeyS__c, KeyN__c FROM SeKey__c ORDER BY CreatedDate, Id]) s += ' "' + z.get(f) + '"/' + z.Note__c; List<String> q = new List<String>(); for (String t : v) q.add('"' + t + '"');
        System.assert(false, 'OBS sent ' + String.join(q, ',') + ': ' + String.join(o, ' / ') + ' | stored' + s + ' | triggers ' + String.join(SeState.log, ','));
    }
    @IsTest static void KeyI_same_partial() { go('KeyI__c', new List<String>{ 'abc' }, false); }
    @IsTest static void KeyI_same_atomic() { go('KeyI__c', new List<String>{ 'abc' }, true); }
    @IsTest static void KeyI_trail_partial() { go('KeyI__c', new List<String>{ 'abc ' }, false); }
    @IsTest static void KeyI_trail_atomic() { go('KeyI__c', new List<String>{ 'abc ' }, true); }
    @IsTest static void KeyI_lead_partial() { go('KeyI__c', new List<String>{ ' abc' }, false); }
    @IsTest static void KeyI_lead_atomic() { go('KeyI__c', new List<String>{ ' abc' }, true); }
    @IsTest static void KeyI_upper_partial() { go('KeyI__c', new List<String>{ 'ABC' }, false); }
    @IsTest static void KeyI_upper_atomic() { go('KeyI__c', new List<String>{ 'ABC' }, true); }
    @IsTest static void KeyI_other_partial() { go('KeyI__c', new List<String>{ 'abd' }, false); }
    @IsTest static void KeyI_other_atomic() { go('KeyI__c', new List<String>{ 'abd' }, true); }
    @IsTest static void KeyI_trailupper_partial() { go('KeyI__c', new List<String>{ 'ABC ' }, false); }
    @IsTest static void KeyI_trailupper_atomic() { go('KeyI__c', new List<String>{ 'ABC ' }, true); }
    @IsTest static void KeyI_both_partial() { go('KeyI__c', new List<String>{ 'abc ', 'ABC' }, false); }
    @IsTest static void KeyI_both_atomic() { go('KeyI__c', new List<String>{ 'abc ', 'ABC' }, true); }
    @IsTest static void KeyI_two_partial() { go('KeyI__c', new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void KeyI_two_atomic() { go('KeyI__c', new List<String>{ 'new', 'NEW ' }, true); }
    @IsTest static void KeyS_same_partial() { go('KeyS__c', new List<String>{ 'abc' }, false); }
    @IsTest static void KeyS_same_atomic() { go('KeyS__c', new List<String>{ 'abc' }, true); }
    @IsTest static void KeyS_trail_partial() { go('KeyS__c', new List<String>{ 'abc ' }, false); }
    @IsTest static void KeyS_trail_atomic() { go('KeyS__c', new List<String>{ 'abc ' }, true); }
    @IsTest static void KeyS_lead_partial() { go('KeyS__c', new List<String>{ ' abc' }, false); }
    @IsTest static void KeyS_lead_atomic() { go('KeyS__c', new List<String>{ ' abc' }, true); }
    @IsTest static void KeyS_upper_partial() { go('KeyS__c', new List<String>{ 'ABC' }, false); }
    @IsTest static void KeyS_upper_atomic() { go('KeyS__c', new List<String>{ 'ABC' }, true); }
    @IsTest static void KeyS_other_partial() { go('KeyS__c', new List<String>{ 'abd' }, false); }
    @IsTest static void KeyS_other_atomic() { go('KeyS__c', new List<String>{ 'abd' }, true); }
    @IsTest static void KeyS_trailupper_partial() { go('KeyS__c', new List<String>{ 'ABC ' }, false); }
    @IsTest static void KeyS_trailupper_atomic() { go('KeyS__c', new List<String>{ 'ABC ' }, true); }
    @IsTest static void KeyS_both_partial() { go('KeyS__c', new List<String>{ 'abc ', 'ABC' }, false); }
    @IsTest static void KeyS_both_atomic() { go('KeyS__c', new List<String>{ 'abc ', 'ABC' }, true); }
    @IsTest static void KeyS_two_partial() { go('KeyS__c', new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void KeyS_two_atomic() { go('KeyS__c', new List<String>{ 'new', 'NEW ' }, true); }
    @IsTest static void KeyN_same_partial() { go('KeyN__c', new List<String>{ 'abc' }, false); }
    @IsTest static void KeyN_same_atomic() { go('KeyN__c', new List<String>{ 'abc' }, true); }
    @IsTest static void KeyN_trail_partial() { go('KeyN__c', new List<String>{ 'abc ' }, false); }
    @IsTest static void KeyN_trail_atomic() { go('KeyN__c', new List<String>{ 'abc ' }, true); }
    @IsTest static void KeyN_lead_partial() { go('KeyN__c', new List<String>{ ' abc' }, false); }
    @IsTest static void KeyN_lead_atomic() { go('KeyN__c', new List<String>{ ' abc' }, true); }
    @IsTest static void KeyN_upper_partial() { go('KeyN__c', new List<String>{ 'ABC' }, false); }
    @IsTest static void KeyN_upper_atomic() { go('KeyN__c', new List<String>{ 'ABC' }, true); }
    @IsTest static void KeyN_other_partial() { go('KeyN__c', new List<String>{ 'abd' }, false); }
    @IsTest static void KeyN_other_atomic() { go('KeyN__c', new List<String>{ 'abd' }, true); }
    @IsTest static void KeyN_trailupper_partial() { go('KeyN__c', new List<String>{ 'ABC ' }, false); }
    @IsTest static void KeyN_trailupper_atomic() { go('KeyN__c', new List<String>{ 'ABC ' }, true); }
    @IsTest static void KeyN_both_partial() { go('KeyN__c', new List<String>{ 'abc ', 'ABC' }, false); }
    @IsTest static void KeyN_both_atomic() { go('KeyN__c', new List<String>{ 'abc ', 'ABC' }, true); }
    @IsTest static void KeyN_two_partial() { go('KeyN__c', new List<String>{ 'new', 'NEW ' }, false); }
    @IsTest static void KeyN_two_atomic() { go('KeyN__c', new List<String>{ 'new', 'NEW ' }, true); }
}
