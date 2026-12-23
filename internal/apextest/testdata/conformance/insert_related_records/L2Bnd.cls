public without sharing class L2Bnd {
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
        Contract ca = new Contract(AccountId = a.Id); Contract cb = new Contract(AccountId = b.Id); insert new List<Contract>{ca, cb};
        Date d = Date.today();
        ins('match', new Order(AccountId = a.Id, ContractId = ca.Id, EffectiveDate = d, Status = 'Draft'));
        ins('mismatch', new Order(AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'));
        ins('noAccount', new Order(ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'));
        ins('nullAccount', new Order(AccountId = null, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'));
        ins('noAccountNoContract', new Order(EffectiveDate = d, Status = 'Draft'));
        ins('mismatchNoDate', new Order(AccountId = a.Id, ContractId = cb.Id, Status = 'Draft'));
        ins('mismatchNoStatus', new Order(AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d));
        ins('mismatchBadStatus', new Order(AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Nope'));
        ins('mismatchLongName', new Order(Name = 'N'.repeat(90), AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'));
        ins('mismatchFakeOwner', new Order(OwnerId = fake('User'), AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'));
        ins('fakeContract', new Order(AccountId = a.Id, ContractId = fake('Contract'), EffectiveDate = d, Status = 'Draft'));
        partial('mixed', new List<SObject>{new Order(AccountId = a.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft'), new Order(AccountId = b.Id, ContractId = cb.Id, EffectiveDate = d, Status = 'Draft')});
        Order o = new Order(AccountId = a.Id, EffectiveDate = d, Status = 'Draft'); Order m = new Order(AccountId = a.Id, ContractId = ca.Id, EffectiveDate = d, Status = 'Draft'); insert new List<Order>{o, m};
        upd('update.match', new Order(Id = o.Id, ContractId = ca.Id));
        upd('update.mismatch', new Order(Id = o.Id, ContractId = cb.Id));
        upd('update.accountOnly', new Order(Id = m.Id, AccountId = b.Id));
        upd('update.both', new Order(Id = m.Id, AccountId = b.Id, ContractId = cb.Id));
        upd('update.nullContractAndAccount', new Order(Id = m.Id, AccountId = b.Id, ContractId = null));
    }
    static void territories() {
        OperatingHours oh = new OperatingHours(Name = 'H'); insert oh;
        ServiceTerritory act = new ServiceTerritory(Name = 'On', OperatingHoursId = oh.Id, IsActive = true); ServiceTerritory off = new ServiceTerritory(Name = 'Off', OperatingHoursId = oh.Id);
        insert new List<ServiceTerritory>{act, off};
        WorkOrder w = new WorkOrder(ServiceTerritoryId = act.Id); WorkOrder x = new WorkOrder(); insert new List<WorkOrder>{w, x};
        WorkOrderLineItem l = new WorkOrderLineItem(WorkOrderId = w.Id, ServiceTerritoryId = act.Id); insert l;
        ins('wo.active', new WorkOrder(ServiceTerritoryId = act.Id));
        ins('wo.inactive', new WorkOrder(ServiceTerritoryId = off.Id));
        ins('wo.inactiveBadStatus', new WorkOrder(ServiceTerritoryId = off.Id, Status = 'Nope'));
        ins('wo.inactiveLongSubject', new WorkOrder(ServiceTerritoryId = off.Id, Subject = 'N'.repeat(300)));
        ins('wo.inactivePlan', new WorkOrder(ServiceTerritoryId = off.Id, StartDate = System.now(), EndDate = System.now().addDays(-2)));
        ins('wo.fake', new WorkOrder(ServiceTerritoryId = fake('ServiceTerritory')));
        partial('wo.mixed', new List<SObject>{new WorkOrder(ServiceTerritoryId = off.Id), new WorkOrder(ServiceTerritoryId = act.Id), new WorkOrder()});
        ins('line.active', new WorkOrderLineItem(WorkOrderId = w.Id, ServiceTerritoryId = act.Id));
        ins('line.inactive', new WorkOrderLineItem(WorkOrderId = w.Id, ServiceTerritoryId = off.Id));
        ins('line.inactiveNoOrder', new WorkOrderLineItem(ServiceTerritoryId = off.Id));
        ins('appt.inactive', new ServiceAppointment(ParentRecordId = w.Id, ServiceTerritoryId = off.Id));
        ins('appt.active', new ServiceAppointment(ParentRecordId = w.Id, ServiceTerritoryId = act.Id));
        upd('wo.update.inactive', new WorkOrder(Id = x.Id, ServiceTerritoryId = off.Id));
        upd('wo.update.active', new WorkOrder(Id = x.Id, ServiceTerritoryId = act.Id));
        upd('line.update.inactive', new WorkOrderLineItem(Id = l.Id, ServiceTerritoryId = off.Id));
        out.add('deactivate=' + op(false, new List<SObject>{new ServiceTerritory(Id = act.Id, IsActive = false)}));
        upd('wo.update.other', new WorkOrder(Id = w.Id, Subject = 'x'));
        upd('wo.update.sameTerritory', new WorkOrder(Id = w.Id, ServiceTerritoryId = act.Id));
        upd('line.update.other', new WorkOrderLineItem(Id = l.Id, Subject = 'x'));
        upd('line.update.sameTerritory', new WorkOrderLineItem(Id = l.Id, ServiceTerritoryId = act.Id));
    }
    static void lines() {
        WorkOrder w = new WorkOrder(); WorkOrder x = new WorkOrder(); insert new List<WorkOrder>{w, x};
        WorkOrderLineItem a = new WorkOrderLineItem(WorkOrderId = w.Id); WorkOrderLineItem b = new WorkOrderLineItem(WorkOrderId = x.Id); insert new List<WorkOrderLineItem>{a, b};
        WorkOrderLineItem c = new WorkOrderLineItem(WorkOrderId = w.Id); insert c;
        ins('same', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = a.Id));
        ins('other', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = b.Id));
        ins('otherBadStatus', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = b.Id, Status = 'Nope'));
        ins('noOrder', new WorkOrderLineItem(ParentWorkOrderLineItemId = a.Id));
        ins('fakeOrder', new WorkOrderLineItem(WorkOrderId = fake('WorkOrder'), ParentWorkOrderLineItemId = a.Id));
        OperatingHours oh = new OperatingHours(Name = 'H'); insert oh; ServiceTerritory off = new ServiceTerritory(Name = 'Off', OperatingHoursId = oh.Id); insert off;
        ins('otherAndInactive', new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = b.Id, ServiceTerritoryId = off.Id));
        partial('mixed', new List<SObject>{new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = b.Id), new WorkOrderLineItem(WorkOrderId = w.Id, ParentWorkOrderLineItemId = a.Id)});
        upd('update.same', new WorkOrderLineItem(Id = c.Id, ParentWorkOrderLineItemId = a.Id));
        upd('update.other', new WorkOrderLineItem(Id = c.Id, ParentWorkOrderLineItemId = b.Id));
        upd('update.self', new WorkOrderLineItem(Id = c.Id, ParentWorkOrderLineItemId = c.Id));
    }
    static void roles() {
        UserRole r = new UserRole(Name = 'R', DeveloperName = 'L2R'); insert r; UserRole child = new UserRole(Name = 'C', DeveloperName = 'L2C', ParentRoleId = r.Id); insert child;
        ins('noRole', new UserRole(Name = 'X', ForecastUserId = UserInfo.getUserId()));
        ins('noRoleNoName', new UserRole(ForecastUserId = UserInfo.getUserId()));
        ins('fake', new UserRole(Name = 'X', ForecastUserId = fake('User')));
        ins('wrongType', new UserRole(Name = 'X', ForecastUserId = r.Id));
        upd('update.noRole', new UserRole(Id = r.Id, ForecastUserId = UserInfo.getUserId()));
        upd('update.null', new UserRole(Id = r.Id, ForecastUserId = null));
        out.add('assign=' + op(false, new List<SObject>{new User(Id = UserInfo.getUserId(), UserRoleId = r.Id)}));
        upd('update.inRole', new UserRole(Id = r.Id, ForecastUserId = UserInfo.getUserId()));
        upd('update.childOfRole', new UserRole(Id = child.Id, ForecastUserId = UserInfo.getUserId()));
        ins('insert.parentRole', new UserRole(Name = 'X', ParentRoleId = r.Id, ForecastUserId = UserInfo.getUserId()));
        q('user', 'SELECT ForecastEnabled FROM User WHERE Id = \'' + UserInfo.getUserId() + '\'');
    }
    static SObject rec(String ref) { return mk('Recommendation', new Map<String, Object>{'Name' => 'R', 'Description' => 'D', 'AcceptanceLabel' => 'Y', 'RejectionLabel' => 'N', 'ActionReference' => ref}); }
    static void recs() {
        for (String ref : new List<String>{'L2Auto', 'l2auto', 'L2Screen', 'L2Draft', 'Missing', 'c__L2Auto', '', null, ' ', 'Bad name'}) ins('ref.' + ref, rec(ref));
        SObject r = rec('Missing'); r.put('Name', null); ins('noName', r);
        r = rec('Missing'); r.put('Description', 'x'.repeat(300)); ins('longDescription', r);
        r = rec('Missing'); r.put('AcceptanceLabel', null); ins('noAccept', r);
        r = rec('L2Auto'); r.put('AcceptanceLabel', null); ins('goodNoAccept', r);
        partial('mixed', new List<SObject>{rec('Missing'), rec('L2Auto'), rec('Other')});
        SObject g = rec('L2Auto'); out.add('good=' + op(true, new List<SObject>{g}));
        if (g.Id != null) {
            q('stored', 'SELECT ActionReference, IsActionActive FROM Recommendation WHERE Id = \'' + g.Id + '\'');
            SObject u = mk('Recommendation', new Map<String, Object>{'Id' => g.Id, 'ActionReference' => 'Missing'}); upd('update.missing', u);
            u = mk('Recommendation', new Map<String, Object>{'Id' => g.Id, 'Name' => 'S'}); upd('update.name', u);
            u = mk('Recommendation', new Map<String, Object>{'Id' => g.Id, 'ActionReference' => 'L2Draft'}); upd('update.draft', u);
        }
    }
    static void partners() {
        Account a = new Account(Name = 'A'); Account b = new Account(Name = 'B'); insert new List<Account>{a, b};
        Opportunity o = new Opportunity(Name = 'O', AccountId = a.Id, StageName = 'Prospecting', CloseDate = Date.today()); Opportunity n = new Opportunity(Name = 'N', StageName = 'Prospecting', CloseDate = Date.today()); insert new List<Opportunity>{o, n};
        List<Map<String, Object>> shapes = new List<Map<String, Object>>{
            new Map<String, Object>{'OpportunityId' => o.Id, 'AccountToId' => b.Id},
            new Map<String, Object>{'OpportunityId' => o.Id, 'AccountToId' => b.Id, 'AccountFromId' => null},
            new Map<String, Object>{'OpportunityId' => n.Id, 'AccountToId' => b.Id},
            new Map<String, Object>{'AccountFromId' => a.Id, 'AccountToId' => b.Id},
            new Map<String, Object>{'AccountFromId' => a.Id, 'AccountToId' => b.Id, 'OpportunityId' => null},
            new Map<String, Object>{'AccountToId' => b.Id},
            new Map<String, Object>{'AccountToId' => b.Id, 'AccountFromId' => null},
            new Map<String, Object>{'AccountToId' => b.Id, 'AccountFromId' => null, 'OpportunityId' => null},
            new Map<String, Object>{'AccountFromId' => a.Id},
            new Map<String, Object>{'OpportunityId' => o.Id},
            new Map<String, Object>{'AccountFromId' => a.Id, 'AccountToId' => a.Id},
            new Map<String, Object>{'OpportunityId' => o.Id, 'AccountToId' => a.Id},
            new Map<String, Object>()};
        Integer i = 0;
        for (Map<String, Object> s : shapes) {
            SObject p = mk('AccountPartner', s); Savepoint sp = Database.setSavepoint();
            out.add('shape' + (i++) + '=' + op(true, new List<SObject>{p}));
            if (p.Id != null) {
                List<String> rows = new List<String>();
                for (SObject r : Database.query('SELECT Id, OpportunityId, AccountFromId, AccountToId, Role, IsPrimary, ReversePartnerId FROM AccountPartner')) {
                    rows.add((r.Id == p.Id ? 'self' : 'rev') + '[opp=' + name3(r.get('OpportunityId'), o.Id, n.Id) + ' from=' + name3(r.get('AccountFromId'), a.Id, b.Id) + ' to=' + name3(r.get('AccountToId'), a.Id, b.Id) + ' primary=' + r.get('IsPrimary') + ' reverse=' + (r.get('ReversePartnerId') != null) + ']');
                }
                rows.sort(); out.add('  rows=' + String.join(rows, ' '));
            }
            Database.rollback(sp);
        }
    }
    static String name3(Object v, Id a, Id b) { return v == null ? 'null' : v == a ? 'first' : v == b ? 'second' : 'other'; }
    static void metrics() {
        for (String n : new List<String>{'OrgMetric', 'OrgMetricScanSummary', 'OrgMetricScanResult'}) {
            if (!Schema.getGlobalDescribe().containsKey(n.toLowerCase())) { out.add(n + '=absent'); continue; }
            ins(n + '.empty', mk(n, new Map<String, Object>()));
            partial(n + '.two', new List<SObject>{mk(n, new Map<String, Object>()), mk(n, new Map<String, Object>())});
        }
        ins('OrgMetric.badType', mk('OrgMetric', new Map<String, Object>{'FeatureType' => 'Nope'}));
        ins('OrgMetric.fakeSummary', mk('OrgMetric', new Map<String, Object>{'LatestOrgMetricScanSummaryId' => fake('OrgMetricScanSummary')}));
        ins('OrgMetricScanSummary.fakeMetric', mk('OrgMetricScanSummary', new Map<String, Object>{'OrgMetricId' => fake('OrgMetric')}));
    }
    static void chats() {
        for (String n : new List<String>{'LiveChatVisitor', 'LiveChatTranscript', 'LiveChatTranscriptEvent', 'LiveChatTranscriptSkill', 'LiveAgentSession', 'LiveChatBlockingRule', 'LiveChatDeployment', 'LiveChatButton', 'LiveChatUserConfig', 'LiveChatSensitiveDataRule', 'QuickText', 'Skill'}) {
            Schema.SObjectType t = Schema.getGlobalDescribe().get(n.toLowerCase());
            if (t == null) { out.add(n + '=absent'); continue; }
            if (!t.getDescribe().isCreateable()) { out.add(n + '=notCreateable'); continue; }
            ins(n + '.empty', mk(n, new Map<String, Object>()));
        }
        ins('Transcript.fakeVisitor', mk('LiveChatTranscript', new Map<String, Object>{'LiveChatVisitorId' => fake('LiveChatVisitor')}));
        ins('Transcript.badStatus', mk('LiveChatTranscript', new Map<String, Object>{'Status' => 'Nope'}));
        ins('Event.badType', mk('LiveChatTranscriptEvent', new Map<String, Object>{'Type' => 'Nope'}));
        ins('Event.fakeTranscript', mk('LiveChatTranscriptEvent', new Map<String, Object>{'LiveChatTranscriptId' => fake('LiveChatTranscript')}));
        partial('Event.two', new List<SObject>{mk('LiveChatTranscriptEvent', new Map<String, Object>()), mk('LiveChatTranscriptEvent', new Map<String, Object>())});
    }
    public static String run(Integer part) {
        try {
            if (part == 0) orders(); else if (part == 1) territories(); else if (part == 2) lines(); else if (part == 3) roles();
            else if (part == 4) recs(); else if (part == 5) partners(); else if (part == 6) metrics(); else chats();
        } catch (Exception e) { out.add('STOP=' + e.getTypeName() + ':' + mask(e.getMessage()) + ' line ' + e.getLineNumber()); }
        return 'BND|' + String.join(out, '\n');
    }
}
