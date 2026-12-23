public without sharing class L2Bnb {
    public class OutException extends Exception {}
    static List<String> out = new List<String>();
    static String mask(String s) {
        return s == null ? null : s.replaceAll('\\b[0-9a-zA-Z]{15}([A-Z0-5]{3})?\\b(?<=\\d[0-9a-zA-Z]{0,17})', '<id>');
    }
    static String op(Boolean ins, List<SObject> rows) {
        try {
            if (ins) insert rows; else update rows;
            return 'ok';
        } catch (DmlException e) {
            List<String> parts = new List<String>();
            for (Integer i = 0; i < e.getNumDml(); i++) parts.add(e.getDmlIndex(i) + ':' + e.getDmlType(i) + ':' + e.getDmlMessage(i) + ':' + e.getDmlFieldNames(i));
            return mask(String.join(parts, ' // '));
        } catch (Exception e) { return e.getTypeName() + ':' + mask(e.getMessage()); }
    }
    static void ins(String label, SObject row) { ins(label, new List<SObject>{row}); }
    static void ins(String label, List<SObject> rows) {
        Savepoint sp = Database.setSavepoint(); out.add(label + '=' + op(true, rows)); Database.rollback(sp);
    }
    static void upd(String label, SObject row) {
        Savepoint sp = Database.setSavepoint(); out.add(label + '=' + op(false, new List<SObject>{row})); Database.rollback(sp);
    }
    static void partial(String label, List<SObject> rows) {
        Savepoint sp = Database.setSavepoint(); List<String> r = new List<String>();
        for (Database.SaveResult s : Database.insert(rows, false)) {
            List<String> es = new List<String>();
            for (Database.Error e : s.getErrors()) es.add(e.getStatusCode() + ':' + e.getMessage() + ':' + e.getFields());
            r.add(s.isSuccess() ? 'ok' : mask(String.join(es, ' & ')));
        }
        out.add(label + '=' + String.join(r, ' // ')); Database.rollback(sp);
    }
    static SObject mk(String n, Map<String, Object> f) {
        SObject r = Schema.getGlobalDescribe().get(n.toLowerCase()).newSObject();
        for (String k : f.keySet()) r.put(k, f.get(k));
        return r;
    }
    static void q(String label, String soql) {
        try { out.add(label + '=' + JSON.serialize(Database.query(soql))); } catch (Exception e) { out.add(label + '=' + e.getMessage()); }
    }
    static Id fake(String n) { return Id.valueOf(Schema.getGlobalDescribe().get(n.toLowerCase()).getDescribe().getKeyPrefix() + '000000000001'); }

    static void orders() {
        Account a = new Account(Name = 'A'); Account b = new Account(Name = 'B'); insert new List<Account>{a, b};
        Contract cb = new Contract(AccountId = b.Id); insert cb; Date d = Date.today();
        Order o = new Order(ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'); insert o;
        out.add('memory=' + name3(o.AccountId, a.Id, b.Id));
        out.add('stored=' + name3([SELECT AccountId FROM Order WHERE Id = :o.Id].AccountId, a.Id, b.Id));
        upd('update.other', new Order(Id = o.Id, Description = 'x'));
        upd('update.nullAccount', new Order(Id = o.Id, AccountId = null));
        upd('update.nullContract', new Order(Id = o.Id, ContractId = null));
        out.add('nullContractOp=' + op(false, new List<SObject>{new Order(Id = o.Id, ContractId = null)}));
        out.add('afterNull=' + name3([SELECT AccountId FROM Order WHERE Id = :o.Id].AccountId, a.Id, b.Id));
        Order e = new Order(AccountId = a.Id, EffectiveDate = d, Status = 'Draft'); insert e;
        out.add('nullAccountWithContract=' + op(false, new List<SObject>{new Order(Id = e.Id, AccountId = null, ContractId = cb.Id)}));
        out.add('afterSwap=' + name3([SELECT AccountId FROM Order WHERE Id = :e.Id].AccountId, a.Id, b.Id));
        update new Order(Id = e.Id, AccountId = null); out.add('afterNullAccount=' + name3([SELECT AccountId FROM Order WHERE Id = :e.Id].AccountId, a.Id, b.Id));
        delete cb; out.add('deletedContract=' + op(true, new List<SObject>{new Order(AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft')}));
    }
    static void territories() {
        OperatingHours oh = new OperatingHours(Name = 'H'); insert oh;
        ServiceTerritory off = new ServiceTerritory(Name = 'Off', OperatingHoursId = oh.Id); insert off;
        WorkOrder w = new WorkOrder(); insert w; WorkOrderLineItem l = new WorkOrderLineItem(WorkOrderId = w.Id); insert l;
        ServiceAppointment s = new ServiceAppointment(ParentRecordId = w.Id); insert s;
        ins('appt.noParent', new ServiceAppointment(ServiceTerritoryId = off.Id));
        ins('appt.badStatus', new ServiceAppointment(ParentRecordId = w.Id, ServiceTerritoryId = off.Id, Status = 'Nope'));
        ins('appt.badDates', new ServiceAppointment(ParentRecordId = w.Id, ServiceTerritoryId = off.Id, EarliestStartTime = System.now(), DueDate = System.now().addDays(-2)));
        ins('line.fakeOrder', new WorkOrderLineItem(WorkOrderId = fake('WorkOrder'), ServiceTerritoryId = off.Id));
        ins('line.fakeParent', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = fake('WorkOrderLineItem'), ServiceTerritoryId = off.Id));
        ins('line.fakeParentOnly', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = fake('WorkOrderLineItem')));
        ins('wo.fakeAccount', new WorkOrder(AccountId = fake('Account'), ServiceTerritoryId = off.Id));
        upd('appt.update', new ServiceAppointment(Id = s.Id, ServiceTerritoryId = off.Id));
        upd('wo.update.badStatus', new WorkOrder(Id = w.Id, ServiceTerritoryId = off.Id, Status = 'Nope'));
        upd('wo.badStatus', new WorkOrder(Id = w.Id, Status = 'Nope'));
        delete off; ins('wo.deleted', new WorkOrder(ServiceTerritoryId = off.Id));
    }
    static void lines() {
        WorkOrder w = new WorkOrder(); insert w;
        WorkOrderLineItem a = new WorkOrderLineItem(WorkOrderId = w.Id); insert a; WorkOrderLineItem b = new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = a.Id); insert b;
        WorkOrderLineItem c = new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = b.Id); insert c;
        upd('cycle2', new WorkOrderLineItem(Id = a.Id, ParentWorkOrderLineItemId = b.Id));
        upd('cycle3', new WorkOrderLineItem(Id = a.Id, ParentWorkOrderLineItemId = c.Id));
        for (WorkOrderLineItem r : [SELECT Id, RootWorkOrderLineItemId FROM WorkOrderLineItem ORDER BY LineItemNumber]) out.add('root=' + (r.RootWorkOrderLineItemId == a.Id ? 'a' : r.RootWorkOrderLineItemId == null ? 'null' : 'other'));
    }
    static void roles() {}
    static void recs() {}
    static List<String> partnerRows(String n, Account a, Account b, Opportunity o) {
        List<String> rows = new List<String>();
        try {
            for (SObject r : Database.query('SELECT Id, OpportunityId, AccountToId, Role, IsPrimary, ReversePartnerId' + (n == 'OpportunityPartner' ? '' : ', AccountFromId') + ' FROM ' + n)) {
                Map<String, Object> m = r.getPopulatedFieldsAsMap(); List<String> cells = new List<String>();
                List<String> keys = new List<String>(m.keySet()); keys.sort();
                for (String k : keys) if (k.endsWith('Id') && k != 'Id' && !k.endsWith('ById')) cells.add(k + '=' + (m.get(k) == o.Id ? 'opp' : name3(m.get(k), a.Id, b.Id)));
                    else if (k == 'Role' || k.startsWith('Is')) cells.add(k + '=' + m.get(k));
                rows.add(String.join(cells, ','));
            }
        } catch (Exception e) { rows.add(mask(e.getMessage())); }
        rows.sort(); return rows;
    }
    static void partners() {
        Account a = new Account(Name = 'A'); Account b = new Account(Name = 'B'); insert new List<Account>{a, b};
        Opportunity o = new Opportunity(Name = 'O', AccountId = a.Id, StageName = 'Prospecting', CloseDate = Date.today()); insert o;
        for (Integer i = 0; i < 6; i++) {
            Savepoint sp = Database.setSavepoint();
            Map<String, Object> f = new Map<String, Object>{'AccountToId' => b.Id};
            if (i == 0 || i == 2 || i == 3) f.put('OpportunityId', o.Id); else f.put('AccountFromId', a.Id);
            if (i == 2 || i == 4) { f.put('Role', 'Subcontractor'); }
            if (i == 3 || i == 5) f.put('IsPrimary', true);
            SObject p = mk('AccountPartner', f); out.add('insert' + i + '=' + op(true, new List<SObject>{p}));
            for (String n : new List<String>{'AccountPartner', 'OpportunityPartner', 'Partner'}) out.add(n + i + '=' + String.join(partnerRows(n, a, b, o), ' | '));
            if (p.Id != null) {
                String self = p.Id; SObject back = Database.query('SELECT Id, ReversePartnerId FROM AccountPartner WHERE Id = :self');
                Id rev = (Id) back.get('ReversePartnerId');
                try { delete Database.query('SELECT Id FROM AccountPartner WHERE Id = :self'); out.add('delete=ok'); } catch (Exception e) { out.add('delete=' + mask(e.getMessage())); }
                out.add('left' + i + '=' + String.join(partnerRows('AccountPartner', a, b, o), ' | '));
            }
            Database.rollback(sp);
        }
    }
    static void metrics() {
        SObject m = mk('OrgMetric', new Map<String, Object>()); Savepoint sp = Database.setSavepoint();
        try { upsert m; out.add('upsert=ok'); } catch (DmlException e) { out.add('upsert=' + e.getDmlType(0) + ':' + e.getDmlMessage(0)); } catch (Exception e) { out.add('upsert=' + mask(e.getMessage())); }
        Database.rollback(sp);
        ins('loaded', Schema.getGlobalDescribe().get('orgmetric').newSObject(null, true));
        ins('loadedSummary', Schema.getGlobalDescribe().get('orgmetricscansummary').newSObject(null, true));
    }
    static void chats() {}
    static String name3(Object v, Id a, Id b) { return v == null ? 'null' : v == a ? 'first' : v == b ? 'second' : 'other'; }
    public static String run(Integer part) {
        try {
            if (part == 0) orders(); else if (part == 1) territories(); else if (part == 2) lines(); else if (part == 3) roles();
            else if (part == 4) recs(); else if (part == 5) partners(); else if (part == 6) metrics(); else chats();
        } catch (Exception e) { out.add('STOP=' + e.getTypeName() + ':' + mask(e.getMessage()) + ' line ' + e.getLineNumber()); }
        return 'BND|' + String.join(out, '\n');
    }
}
