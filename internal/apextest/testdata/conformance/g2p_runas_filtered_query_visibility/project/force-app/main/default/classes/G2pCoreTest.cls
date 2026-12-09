@IsTest
private with sharing class G2pCoreTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    static User reader() {
        return G2pFix.user('G2p Reader');
    }

    // Static SOQL with the filtered Contact predicate (Contact sharing model
    // omitted from the deployed metadata).
    with sharing class StaticProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            List<Contact> exact = [SELECT Id FROM Contact WHERE AccountId = :s.parent AND LastName = 'Probe Match'];
            row.put('exact', G2pFix.labels(exact, s.names));
            row.put('byId', [SELECT Id FROM Contact WHERE Id = :s.child].size());
            row.put('parentOnly', G2pFix.labels([SELECT Id FROM Contact WHERE AccountId = :s.parent ORDER BY FirstName], s.names));
            row.put('otherParent', [SELECT Id FROM Contact WHERE AccountId = :s.other AND LastName = 'Probe Match'].size());
            row.put('parentVisible', [SELECT Id FROM Account WHERE Id = :s.parent].size());
            return row;
        }
    }

    @IsTest static void staticRead() {
        G2pFix.Seed s = new G2pFix.Seed();
        Map<String, Object> obs = G2pFix.lifecycle(new StaticProbe(), s, reader(), 'Read');
        Organization org = [SELECT DefaultContactAccess, DefaultAccountAccess FROM Organization];
        obs.put('defaultContactAccess', org.DefaultContactAccess);
        obs.put('defaultAccountAccess', org.DefaultAccountAccess);
        G2pFix.report('staticRead', obs);
    }

    @IsTest static void staticEdit() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('staticEdit', G2pFix.lifecycle(new StaticProbe(), s, reader(), 'Edit'));
    }

    with sharing class InheritedProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            row.put('fromWith', G2pFix.labels(G2pInheritedSel.rows(s.parent), s.names));
            row.put('fromWithout', G2pFix.labels(G2pWithoutCaller.rows(s.parent), s.names));
            row.put('without', G2pFix.labels(G2pWithoutCaller.direct(s.parent), s.names));
            return row;
        }
    }

    @IsTest static void inheritedRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('inheritedRows', G2pFix.lifecycle(new InheritedProbe(), s, reader(), 'Read'));
    }

    with sharing class DynamicProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            List<Id> accountIds = s.accountIds;
            String lastName = 'Probe Match';
            Map<String, Object> row = new Map<String, Object>();
            row.put('static', G2pFix.labels([SELECT Id FROM Contact WHERE AccountId IN :accountIds AND LastName = :lastName ORDER BY FirstName], s.names));
            row.put('dynamic', G2pFix.labels(Database.query('SELECT Id FROM Contact WHERE AccountId IN :accountIds AND LastName = :lastName ORDER BY FirstName'), s.names));
            return row;
        }
    }

    @IsTest static void dynamicRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('dynamicRows', G2pFix.lifecycle(new DynamicProbe(), s, reader(), 'Read'));
    }

    with sharing class AggregateProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            List<Id> accountIds = s.accountIds;
            Map<String, Object> row = new Map<String, Object>();
            row.put('count', [SELECT COUNT() FROM Contact WHERE AccountId IN :accountIds]);
            row.put('countMatch', [SELECT COUNT() FROM Contact WHERE AccountId IN :accountIds AND LastName = 'Probe Match']);
            Map<String, Object> byAccount = new Map<String, Object>();
            for (AggregateResult r : [SELECT AccountId a, COUNT(Id) n FROM Contact WHERE AccountId IN :accountIds GROUP BY AccountId]) {
                byAccount.put(s.names.get((Id) r.get('a')), r.get('n'));
            }
            row.put('byAccount', byAccount);
            Map<String, Object> byName = new Map<String, Object>();
            for (AggregateResult r : [SELECT LastName l, COUNT(Id) n FROM Contact WHERE AccountId IN :accountIds GROUP BY LastName]) {
                byName.put((String) r.get('l'), r.get('n'));
            }
            row.put('byName', byName);
            return row;
        }
    }

    @IsTest static void aggregateRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('aggregateRows', G2pFix.lifecycle(new AggregateProbe(), s, reader(), 'Read'));
    }

    with sharing class WindowProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            row.put('all', names([SELECT LastName FROM Contact WHERE LastName LIKE 'G2pW%' ORDER BY LastName]));
            row.put('limit2', names([SELECT LastName FROM Contact WHERE LastName LIKE 'G2pW%' ORDER BY LastName LIMIT 2]));
            row.put('limit2offset1', names([SELECT LastName FROM Contact WHERE LastName LIKE 'G2pW%' ORDER BY LastName LIMIT 2 OFFSET 1]));
            row.put('descLimit1', names([SELECT LastName FROM Contact WHERE LastName LIKE 'G2pW%' ORDER BY LastName DESC LIMIT 1]));
            return row;
        }
    }

    static List<String> names(List<Contact> rows) {
        List<String> out = new List<String>();
        for (Contact c : rows) {
            out.add(c.LastName);
        }
        return out;
    }

    @IsTest static void windowRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        // Odd names sit on the hidden parent, even names on the shared parent.
        List<Contact> rows = new List<Contact>();
        for (Integer i = 1; i <= 6; i++) {
            rows.add(new Contact(LastName = 'G2pW' + i, AccountId = Math.mod(i, 2) == 0 ? s.parent : s.other));
        }
        insert rows;
        G2pFix.report('windowRows', G2pFix.lifecycle(new WindowProbe(), s, reader(), 'Read'));
    }

    with sharing class RelationProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            List<Id> accountIds = s.accountIds;
            Map<String, Object> row = new Map<String, Object>();
            Map<String, Object> sub = new Map<String, Object>();
            for (Account a : [SELECT Id, (SELECT Id FROM Contacts ORDER BY FirstName) FROM Account WHERE Id IN :accountIds]) {
                sub.put(s.names.get(a.Id), G2pFix.labels(a.Contacts, s.names));
            }
            row.put('subquery', sub);
            List<Contact> child = [SELECT Id, Account.Name, ReportsToId, ReportsTo.LastName, ReportsTo.FirstName FROM Contact WHERE Id = :s.child];
            row.put('childRows', child.size());
            if (!child.isEmpty()) {
                row.put('accountName', child[0].Account == null ? null : child[0].Account.Name);
                row.put('reportsToIdSet', child[0].ReportsToId != null);
                row.put('reportsToIsElsewhere', child[0].ReportsToId == s.elsewhere);
                row.put('reportsToNull', child[0].ReportsTo == null);
                row.put('reportsToFirstName', child[0].ReportsTo == null ? null : child[0].ReportsTo.FirstName);
            }
            List<Contact> lookups = [SELECT Id, ReportsTo.FirstName FROM Contact WHERE ReportsTo.LastName = 'Probe Match'];
            row.put('byLookupFilter', G2pFix.labels(lookups, s.names));
            return row;
        }
    }

    @IsTest static void relationRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('relationRows', G2pFix.lifecycle(new RelationProbe(), s, reader(), 'Read'));
    }

    static List<String> drain(Database.QueryLocator ql, Map<Id, String> names) {
        List<String> out = new List<String>();
        Database.QueryLocatorIterator it = ql.iterator();
        while (it.hasNext()) {
            Id i = (Id) it.next().get('Id');
            out.add(names.containsKey(i) ? names.get(i) : 'unknown');
        }
        return out;
    }

    with sharing class Locators {
        Database.QueryLocator open(List<Id> accountIds) {
            return Database.getQueryLocator([SELECT Id FROM Contact WHERE AccountId IN :accountIds ORDER BY FirstName]);
        }
    }

    @IsTest static void locatorRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        User viewer = reader();
        Locators l = new Locators();
        Map<String, Object> obs = new Map<String, Object>();
        Database.QueryLocator beforeGrant;
        System.runAs(viewer) {
            beforeGrant = l.open(s.accountIds);
            obs.put('unsharedFresh', drain(l.open(s.accountIds), s.names));
        }
        AccountShare share = G2pFix.grant(s.parent, viewer.Id, 'Read');
        Database.QueryLocator duringGrant;
        System.runAs(viewer) {
            obs.put('openedBeforeGrantReadDuring', drain(beforeGrant, s.names));
            duringGrant = l.open(s.accountIds);
            obs.put('sharedFresh', drain(l.open(s.accountIds), s.names));
        }
        delete share;
        System.runAs(viewer) {
            obs.put('openedDuringGrantReadAfterRevoke', drain(duringGrant, s.names));
            obs.put('revokedFresh', drain(l.open(s.accountIds), s.names));
        }
        G2pFix.report('locatorRows', obs);
    }

    with sharing class AccessProbe extends G2pFix.Probe {
        Id viewerId;
        AccessProbe(Id viewerId) {
            this.viewerId = viewerId;
        }
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            List<UserRecordAccess> direct = [SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess WHERE UserId = :viewerId AND RecordId = :s.child];
            row.put('directRows', direct.size());
            if (!direct.isEmpty()) {
                row.put('directRead', direct[0].HasReadAccess);
                row.put('directEdit', direct[0].HasEditAccess);
            }
            List<UserRecordAccess> acct = [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :viewerId AND RecordId = :s.parent];
            row.put('accountRead', acct.isEmpty() ? null : acct[0].HasReadAccess);
            List<Contact> rel = [SELECT Id, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess FROM Contact WHERE Id = :s.child];
            row.put('relationRows', rel.size());
            if (!rel.isEmpty()) {
                row.put('relationRead', rel[0].UserRecordAccess.HasReadAccess);
                row.put('relationEdit', rel[0].UserRecordAccess.HasEditAccess);
            }
            return row;
        }
    }

    @IsTest static void accessRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        User viewer = reader();
        G2pFix.report('accessRows', G2pFix.lifecycle(new AccessProbe(viewer.Id), s, viewer, 'Read'));
    }

    with sharing class SearchProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            List<List<SObject>> plain = [FIND 'Probe' IN ALL FIELDS RETURNING Contact(Id ORDER BY FirstName)];
            row.put('plain', G2pFix.labels(plain[0], s.names));
            Test.setFixedSearchResults(new List<Id>{s.child, s.sibling, s.elsewhere});
            List<List<SObject>> fixed = [FIND 'Probe' IN ALL FIELDS RETURNING Contact(Id ORDER BY FirstName)];
            row.put('fixed', G2pFix.labels(fixed[0], s.names));
            Test.setFixedSearchResults(new List<Id>{s.child, s.sibling, s.elsewhere});
            List<String> suggested = new List<String>();
            for (Search.SuggestionResult r : Search.suggest('Probe', 'Contact', null).getSuggestionResults()) {
                Id i = r.getSObject().Id;
                suggested.add(s.names.containsKey(i) ? s.names.get(i) : 'unknown');
            }
            suggested.sort();
            row.put('suggestFixed', suggested);
            return row;
        }
    }

    @IsTest static void searchRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('searchRows', G2pFix.lifecycle(new SearchProbe(), s, reader(), 'Read'));
    }

    with sharing class ControllerProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            List<Id> accountIds = s.accountIds;
            Map<String, Object> row = new Map<String, Object>();
            ApexPages.StandardSetController ssc = new ApexPages.StandardSetController(
                Database.getQueryLocator([SELECT Id FROM Contact WHERE AccountId IN :accountIds ORDER BY FirstName]));
            row.put('setSize', ssc.getResultSize());
            row.put('setRecords', G2pFix.labels(ssc.getRecords(), s.names));
            ApexPages.StandardController one = new ApexPages.StandardController(new Contact(Id = s.child));
            row.put('standardIdIsChild', one.getId() == s.child);
            return row;
        }
    }

    @IsTest static void controllerRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('controllerRows', G2pFix.lifecycle(new ControllerProbe(), s, reader(), 'Read'));
    }

    with sharing class FlowProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            for (String name : new List<String>{'G2pGetDefault', 'G2pGetWithSharing', 'G2pGetWithoutSharing'}) {
                try {
                    Flow.Interview run = Flow.Interview.createInterview(name, new Map<String, Object>{'contactId' => (String) s.child});
                    run.start();
                    Object found = run.getVariableValue('foundId');
                    row.put(name, found == null ? 'null' : (found == (String) s.child ? 'child' : 'other'));
                } catch (Exception e) {
                    row.put(name, 'EXCEPTION ' + e.getTypeName());
                }
            }
            return row;
        }
    }

    @IsTest static void flowRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('flowRows', G2pFix.lifecycle(new FlowProbe(), s, reader(), 'Read'));
    }

    with sharing class DuplicateProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            Contact probe = new Contact(FirstName = 'Selected', LastName = 'Probe Match',
                Email = 'selected.match@example.invalid', AccountId = s.parent);
            List<String> matched = new List<String>();
            Integer results = 0;
            for (Datacloud.FindDuplicatesResult r : Datacloud.FindDuplicates.findDuplicates(new List<Contact>{probe})) {
                for (Datacloud.DuplicateResult d : r.getDuplicateResults()) {
                    results++;
                    for (Datacloud.MatchResult m : d.getMatchResults()) {
                        for (Datacloud.MatchRecord rec : m.getMatchRecords()) {
                            Id i = rec.getRecord().Id;
                            matched.add(s.names.containsKey(i) ? s.names.get(i) : 'unknown');
                        }
                    }
                }
            }
            matched.sort();
            row.put('duplicateResults', results);
            row.put('matched', matched);
            return row;
        }
    }

    @IsTest static void duplicateRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        Map<String, Object> obs = G2pFix.lifecycle(new DuplicateProbe(), s, reader(), 'Read');
        List<String> rules = new List<String>();
        for (DuplicateRule r : [SELECT DeveloperName, IsActive FROM DuplicateRule WHERE SobjectType = 'Contact' ORDER BY DeveloperName]) {
            rules.add(r.DeveloperName + '=' + r.IsActive);
        }
        obs.put('contactRules', rules);
        G2pFix.report('duplicateRows', obs);
    }

    with sharing class FileProbe extends G2pFix.Probe {
        Id docId;
        FileProbe(Id docId) {
            this.docId = docId;
        }
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            row.put('links', count('SELECT Id FROM ContentDocumentLink WHERE LinkedEntityId = \'' + s.child + '\''));
            row.put('document', count('SELECT Id FROM ContentDocument WHERE Id = \'' + docId + '\''));
            row.put('versions', count('SELECT Id FROM ContentVersion WHERE ContentDocumentId = \'' + docId + '\''));
            row.put('feedItems', count('SELECT Id FROM FeedItem WHERE ParentId = \'' + s.child + '\''));
            row.put('contactFeed', count('SELECT Id FROM ContactFeed WHERE ParentId = \'' + s.child + '\''));
            return row;
        }
        Object count(String soql) {
            try {
                return Database.query(soql).size();
            } catch (Exception e) {
                return 'EXCEPTION ' + e.getTypeName();
            }
        }
    }

    @IsTest static void fileRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        ContentVersion v = new ContentVersion(Title = 'G2p Note', PathOnClient = 'g2p.txt',
            VersionData = Blob.valueOf('g2p'), FirstPublishLocationId = s.child);
        insert v;
        Id docId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :v.Id].ContentDocumentId;
        insert new FeedItem(ParentId = s.child, Body = 'G2p feed');
        G2pFix.report('fileRows', G2pFix.lifecycle(new FileProbe(docId), s, reader(), 'Read'));
    }

    with sharing class RevokeProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            Map<String, Object> row = new Map<String, Object>();
            row.put('account', [SELECT Id FROM Account WHERE Id = :s.parent].size());
            row.put('accountFiltered', [SELECT Id FROM Account WHERE Name = 'Probe Parent'].size());
            row.put('contacts', G2pFix.labels([SELECT Id FROM Contact WHERE AccountId = :s.parent ORDER BY FirstName], s.names));
            row.put('childById', [SELECT Id FROM Contact WHERE Id = :s.child].size());
            return row;
        }
    }

    // Account share to a public group (viewer is a member) and to a
    // subordinate role user (viewer is the manager), then revoked.
    @IsTest static void accountRevokeRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        RevokeProbe p = new RevokeProbe();
        Map<String, Object> obs = new Map<String, Object>();
        obs.put('group', revokeCycle(p, s, G2pFix.user('G2p Member'), G2pFix.groupId()));
        obs.put('role', revokeCycle(p, s, G2pFix.user('G2p Boss'), G2pFix.user('G2p Worker').Id));
        G2pFix.report('accountRevokeRows', obs);
    }

    static Map<String, Object> revokeCycle(G2pFix.Probe p, G2pFix.Seed s, User viewer, Id target) {
        Map<String, Object> obs = new Map<String, Object>();
        System.runAs(viewer) {
            obs.put('unshared', G2pFix.guarded(p, s));
        }
        AccountShare share = G2pFix.grant(s.parent, target, 'Read');
        System.runAs(viewer) {
            obs.put('shared', G2pFix.guarded(p, s));
        }
        delete share;
        System.runAs(viewer) {
            obs.put('revoked', G2pFix.guarded(p, s));
        }
        return obs;
    }
}
