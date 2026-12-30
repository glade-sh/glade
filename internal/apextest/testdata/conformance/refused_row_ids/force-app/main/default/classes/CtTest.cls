@IsTest private class CtTest {
    static String say(Boolean ok, Id got, Id own, List<Database.Error> e) { return (ok ? 'ok' : 'refused ' + e[0].getStatusCode() + ' ' + e[0].getFields()) + ' getId ' + (got == null ? 'null' : got == own ? 'the record' : 'another'); }
    static void go(String mode) {
        List<String> o = new List<String>(); Id own;
        CtRow__c a = new CtRow__c(Name = 'a', Mode__c = mode); Database.SaveResult s = Database.insert(a, false); o.add('insert: ' + say(s.isSuccess(), s.getId(), a.Id, s.getErrors()) + ' record.Id ' + (a.Id == null ? 'null' : 'set'));
        CtRow__c b = new CtRow__c(Name = 'b', Key__c = 'b', Mode__c = 'good'); insert b; own = b.Id;
        s = Database.update(new CtRow__c(Id = own, Mode__c = mode), false); o.add('update of a new object with the Id: ' + say(s.isSuccess(), s.getId(), own, s.getErrors()));
        b.Mode__c = mode; s = Database.update(b, false); o.add('update: ' + say(s.isSuccess(), s.getId(), own, s.getErrors()));
        CtRow__c g = new CtRow__c(Name = 'g', Mode__c = 'good'); insert g; List<Database.SaveResult> l = Database.update(new List<CtRow__c>{ g, b }, false); o.add('update of two, good row: ' + say(l[0].isSuccess(), l[0].getId(), g.Id, l[0].getErrors()) + ', refused row: ' + say(l[1].isSuccess(), l[1].getId(), own, l[1].getErrors()));
        Database.UpsertResult u = Database.upsert(b, false); o.add('upsert by Id: ' + say(u.isSuccess(), u.getId(), own, u.getErrors()) + ' created ' + u.isCreated());
        u = Database.upsert(new CtRow__c(Name = 'b', Key__c = 'b', Mode__c = mode), CtRow__c.Key__c, false); o.add('upsert by key, stored row: ' + say(u.isSuccess(), u.getId(), own, u.getErrors()) + ' created ' + u.isCreated());
        u = Database.upsert(new CtRow__c(Name = 'n', Key__c = 'n', Mode__c = mode), CtRow__c.Key__c, false); o.add('upsert by key, new row: ' + say(u.isSuccess(), u.getId(), null, u.getErrors()) + ' created ' + u.isCreated());
        try { update b; o.add('update statement: ok'); } catch (DmlException e) { o.add('update statement: getDmlId ' + (e.getDmlId(0) == null ? 'null' : e.getDmlId(0) == own ? 'the record' : 'another')); }
        try { insert new CtRow__c(Name = 'c', Mode__c = mode); o.add('insert statement: ok'); } catch (DmlException e) { o.add('insert statement: getDmlId ' + (e.getDmlId(0) == null ? 'null' : 'set')); }
        System.assert(false, 'OBS ' + mode + ' ; ' + String.join(o, ' ; '));
    }
    @IsTest static void good_x() { go('good'); }
    @IsTest static void rule_x() { go('rule'); }
    @IsTest static void trgBefore_x() { go('trgBefore'); }
    @IsTest static void trgAfter_x() { go('trgAfter'); }
    @IsTest static void flowBefore_x() { go('flowBefore'); }
    @IsTest static void flowField_x() { go('flowField'); }
    @IsTest static void flowAfter_x() { go('flowAfter'); }
}
