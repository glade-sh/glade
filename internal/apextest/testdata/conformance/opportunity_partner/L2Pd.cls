@IsTest
private class L2Pd {
    static List<String> out = new List<String>();
    static Map<String, String> names = new Map<String, String>();
    static String mask(String s) { return s == null ? 'null' : s.replaceAll('\\b[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>'); }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static String label(Object v) {
        if (v == null) return 'null';
        String s = String.valueOf(v);
        return names.containsKey(s) ? names.get(s) : (v instanceof Id ? 'other' : s);
    }
    static void name(SObject r, String n) { names.put(String.valueOf(r.Id), n); }
    static SObject part(Id opp, Id fromId, Id toId) {
        SObject p = Schema.getGlobalDescribe().get('AccountPartner').newSObject();
        if (opp != null) p.put('OpportunityId', opp);
        if (fromId != null) p.put('AccountFromId', fromId);
        p.put('AccountToId', toId);
        return p;
    }
    static void op(String n, String kind, List<SObject> rows) {
        List<String> r = new List<String>();
        try {
            if (kind == 'insert') for (Database.SaveResult x : Database.insert(rows, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
            if (kind == 'update') for (Database.SaveResult x : Database.update(rows, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
            if (kind == 'delete') for (Database.DeleteResult x : Database.delete(rows, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
        } catch (Exception e) { r.add(e.getTypeName() + ' ' + mask(e.getMessage())); }
        out.add(n + '=' + String.join(r, ' | '));
    }
    static void show(String n) {
        for (String t : new List<String>{'AccountPartner', 'OpportunityPartner', 'Partner'}) {
            List<String> r = new List<String>();
            try {
                String q = 'SELECT Id, OpportunityId, AccountToId, ReversePartnerId' + (t == 'OpportunityPartner' ? '' : ', AccountFromId') + ' FROM ' + t;
                for (SObject x : Database.query(q)) {
                    r.add(label(x.Id) + '(from=' + (t == 'OpportunityPartner' ? '-' : label(x.get('AccountFromId'))) + ',to=' + label(x.get('AccountToId')) + ',opp=' + label(x.get('OpportunityId')) + ',rev=' + label(x.get('ReversePartnerId')) + ')');
                }
                r.sort();
                out.add(n + '.' + t + '=' + Database.countQuery('SELECT COUNT() FROM ' + t) + ' ' + String.join(r, ' '));
            } catch (Exception e) { out.add(n + '.' + t + '=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
        }
    }
    static Account a; static Account b; static Opportunity bare; static Opportunity owned;
    static void data() {
        a = new Account(Name = 'a'); b = new Account(Name = 'b'); insert new List<Account>{a, b}; name(a, 'a'); name(b, 'b');
        bare = new Opportunity(Name = 'bare', StageName = 'Prospecting', CloseDate = Date.today());
        owned = new Opportunity(Name = 'owned', StageName = 'Prospecting', CloseDate = Date.today(), AccountId = a.Id);
        insert new List<Opportunity>{bare, owned}; name(bare, 'bare'); name(owned, 'owned');
    }
    static void bin(String n) {
        out.add(n + '.bin=' + Database.query('SELECT Id FROM AccountPartner WHERE IsDeleted = true ALL ROWS').size());
    }
    static void parent(String n, SObject p, SObject row) {
        op('delete', 'delete', new List<SObject>{p}); show('gone'); bin('gone');
        List<String> r = new List<String>();
        try {
            for (Database.UndeleteResult x : Database.undelete(new List<Id>{p.Id}, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
        } catch (Exception e) { r.add(e.getTypeName() + ' ' + mask(e.getMessage())); }
        out.add('undelete=' + String.join(r, ' | ')); show('back'); bin('back'); done();
    }
    static SObject make(Id opp, Id f, Id t) { SObject p = part(opp, f, t); insert p; name(p, 'p'); return p; }
    @IsTest static void pairFrom() { data(); SObject p = make(null, a.Id, b.Id); parent('from', a, p); }
    @IsTest static void pairTo() { data(); SObject p = make(null, a.Id, b.Id); parent('to', b, p); }
    @IsTest static void ownedOppDelete() { data(); SObject p = make(owned.Id, null, b.Id); parent('opp', owned, p); }
    @IsTest static void ownedFrom() { data(); SObject p = make(owned.Id, null, b.Id); parent('from', a, p); }
    @IsTest static void ownedTo() { data(); SObject p = make(owned.Id, null, b.Id); parent('to', b, p); }
    @IsTest static void bareOppDelete() { data(); SObject p = make(bare.Id, null, b.Id); parent('opp', bare, p); }
    @IsTest static void bareTo() { data(); SObject p = make(bare.Id, null, b.Id); parent('to', b, p); }
    @IsTest static void moveRestore() {
        data(); SObject p = make(owned.Id, null, b.Id);
        op('same', 'update', new List<SObject>{new Opportunity(Id = owned.Id, AccountId = a.Id, Name = 'renamed')}); show('same');
        op('other', 'update', new List<SObject>{new Opportunity(Id = bare.Id, AccountId = b.Id)}); show('other');
        Savepoint s = Database.setSavepoint();
        op('move', 'update', new List<SObject>{new Opportunity(Id = owned.Id, AccountId = b.Id)}); show('moved'); bin('moved');
        Database.rollback(s); show('rolled'); done();
    }
    @IsTest static void flags() {
        for (String o : new List<String>{'Account', 'Opportunity', 'AccountPartner'}) {
            List<String> r = new List<String>();
            for (Schema.ChildRelationship c : Schema.getGlobalDescribe().get(o).getDescribe().getChildRelationships()) {
                String k = String.valueOf(c.getChildSObject());
                if (k == 'AccountPartner' || k == 'OpportunityPartner' || k == 'Partner') r.add(k + '.' + c.getField() + ':' + c.getRelationshipName() + ',cascade=' + c.isCascadeDelete() + ',restrict=' + c.isRestrictedDelete());
            }
            r.sort(); out.add(o + '=' + String.join(r, ' '));
        }
        done();
    }
}
