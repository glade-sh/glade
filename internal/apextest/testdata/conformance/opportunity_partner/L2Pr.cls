@IsTest
private class L2Pr {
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
    @IsTest static void bareOpp() {
        data(); SObject p = part(bare.Id, null, b.Id); op('insert', 'insert', new List<SObject>{p}); name(p, 'p'); show('rows');
        String i = p.Id;
        out.add('byId=' + Database.query('SELECT Id FROM AccountPartner WHERE Id = :i').size());
        out.add('childOpp=' + Database.query('SELECT Id, (SELECT Id FROM AccountPartners) FROM Opportunity WHERE Name = \'bare\'')[0].getSObjects('AccountPartners'));
        op('update opp', 'update', new List<SObject>{new Opportunity(Id = bare.Id, AccountId = a.Id)}); show('later'); done();
    }
    @IsTest static void bareDelete() {
        data(); SObject p = part(bare.Id, null, b.Id); insert p; name(p, 'p');
        op('delete', 'delete', new List<SObject>{p}); show('rows'); done();
    }
    @IsTest static void bareDeleteOpp() {
        data(); SObject p = part(bare.Id, null, b.Id); insert p; name(p, 'p');
        op('delete', 'delete', new List<SObject>{bare}); show('rows'); done();
    }
    @IsTest static void bareDeleteAccount() {
        data(); SObject p = part(bare.Id, null, b.Id); insert p; name(p, 'p');
        op('delete', 'delete', new List<SObject>{b}); show('rows'); done();
    }
    @IsTest static void bareTwice() {
        data(); SObject p = part(bare.Id, null, b.Id), q = part(bare.Id, null, b.Id), r = part(bare.Id, null, a.Id);
        op('insert', 'insert', new List<SObject>{p, q, r}); name(p, 'p'); name(r, 'r'); show('rows'); done();
    }
    @IsTest static void ownedOpp() {
        data(); SObject p = part(owned.Id, null, b.Id); op('insert', 'insert', new List<SObject>{p}); name(p, 'p'); show('rows');
        op('clear', 'update', new List<SObject>{new Opportunity(Id = owned.Id, AccountId = null)}); show('cleared'); done();
    }
    @IsTest static void ownedMove() {
        data(); Account c = new Account(Name = 'c'); insert c; name(c, 'c');
        SObject p = part(owned.Id, null, b.Id); insert p; name(p, 'p');
        op('move', 'update', new List<SObject>{new Opportunity(Id = owned.Id, AccountId = c.Id)}); show('moved'); done();
    }
    @IsTest static void mixed() {
        data(); SObject p = part(null, a.Id, b.Id), q = part(bare.Id, null, b.Id), r = part(owned.Id, null, b.Id);
        op('insert', 'insert', new List<SObject>{p, q, r}); name(p, 'p'); name(q, 'q'); name(r, 'r'); show('rows'); done();
    }
    static void field(String o, String f) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(o);
        if (t == null) { out.add(o + '.' + f + '=no object'); return; }
        Schema.SObjectField k = t.getDescribe().fields.getMap().get(f);
        if (k == null) { out.add(o + '.' + f + '=no field'); return; }
        Schema.DescribeFieldResult d = k.getDescribe();
        List<String> refs = new List<String>();
        for (Schema.SObjectType r : d.getReferenceTo()) refs.add(String.valueOf(r) + (r.getDescribe().isCreateable() ? '' : '-'));
        out.add(o + '.' + f + '=' + d.getType() + ',create=' + d.isCreateable() + ',nil=' + d.isNillable() + ',def=' + d.isDefaultedOnCreate() + ',refs=' + String.join(refs, ' '));
    }
    @IsTest static void refs() {
        field('WorkPlan', 'ParentRecordId'); field('ProcessException', 'AttachedToId');
        field('MessagingSession', 'MessagingEndUserId'); field('MessagingSession', 'MessagingChannelId'); field('MessagingSession', 'Status');
        field('MessagingEndUser', 'MessagingChannelId'); field('MessagingEndUser', 'MessageType'); field('MessagingChannel', 'MessageType');
        for (String f : new List<String>{'Status', 'PaymentGatewayName', 'PaymentGatewayProviderId', 'MerchantCredentialId', 'ExternalReference', 'Comments'}) field('PaymentGateway', f);
        field('Payment', 'PaymentGatewayId'); field('PaymentAuthorization', 'PaymentGatewayId'); field('Refund', 'PaymentGatewayId');
        done();
    }
}
