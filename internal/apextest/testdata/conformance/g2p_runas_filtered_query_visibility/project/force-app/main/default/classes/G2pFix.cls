@IsTest
public class G2pFix {
    public static void seedUsers() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name = 'G2pContactRead'];
        UserRole boss = new UserRole(Name = 'G2p Boss', DeveloperName = 'G2pBoss');
        insert boss;
        UserRole worker = new UserRole(Name = 'G2p Worker', DeveloperName = 'G2pWorker', ParentRoleId = boss.Id);
        insert worker;
        Group readers = new Group(Name = 'G2p Readers', DeveloperName = 'G2pReaders', Type = 'Regular');
        insert readers;
        List<User> users = new List<User>{
            newUser(profile.Id, 'G2p Reader', 'g2preadr', null),
            newUser(profile.Id, 'G2p Member', 'g2pmembr', null),
            newUser(profile.Id, 'G2p Boss', 'g2pboss', boss.Id),
            newUser(profile.Id, 'G2p Worker', 'g2pworkr', worker.Id)
        };
        insert users;
        List<PermissionSetAssignment> grants = new List<PermissionSetAssignment>();
        for (User u : users) {
            grants.add(new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = access.Id));
        }
        insert grants;
        insert new GroupMember(GroupId = readers.Id, UserOrGroupId = users[1].Id);
    }

    static User newUser(Id profileId, String lastName, String alias, Id roleId) {
        String address = alias + '.' + UserInfo.getOrganizationId() + '@example.invalid';
        return new User(ProfileId = profileId, LastName = lastName, Alias = alias, Email = address,
            Username = address, TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', UserRoleId = roleId);
    }

    public static User user(String lastName) {
        return [SELECT Id FROM User WHERE LastName = :lastName LIMIT 1];
    }

    public static Id groupId() {
        return [SELECT Id FROM Group WHERE DeveloperName = 'G2pReaders' LIMIT 1].Id;
    }

    public static AccountShare grant(Id accountId, Id userOrGroupId, String level) {
        AccountShare share = new AccountShare(AccountId = accountId, UserOrGroupId = userOrGroupId,
            AccountAccessLevel = level, OpportunityAccessLevel = 'None', CaseAccessLevel = 'None',
            RowCause = 'Manual');
        insert share;
        return share;
    }

    // Labels an ID list by the fixture names so rows hold no record IDs.
    public static List<String> labels(List<SObject> rows, Map<Id, String> names) {
        List<String> out = new List<String>();
        for (SObject row : rows) {
            String name = names.get((Id) row.get('Id'));
            out.add(name == null ? 'unknown' : name);
        }
        return out;
    }

    public static List<String> labelIds(List<Id> ids, Map<Id, String> names) {
        List<String> out = new List<String>();
        for (Id i : ids) {
            String name = names.get(i);
            out.add(name == null ? 'unknown' : name);
        }
        return out;
    }

    // The owner seeds one shared parent and one hidden parent. Contacts:
    // child (shared parent, LastName Probe Match), sibling (shared parent,
    // Probe Miss) and elsewhere (hidden parent, Probe Match). The child
    // reports to elsewhere.
    public class Seed {
        public Id parent;
        public Id other;
        public Id child;
        public Id sibling;
        public Id elsewhere;
        public List<Id> accountIds;
        public Map<Id, String> names = new Map<Id, String>();
        public Seed() {
            Account p = new Account(Name = 'Probe Parent');
            Account o = new Account(Name = 'Probe Other Parent');
            insert new List<Account>{p, o};
            parent = p.Id;
            other = o.Id;
            accountIds = new List<Id>{parent, other};
            Contact e = new Contact(FirstName = 'Elsewhere', LastName = 'Probe Match', AccountId = other,
                Email = 'elsewhere.match@example.invalid');
            insert e;
            Contact c = new Contact(FirstName = 'Selected', LastName = 'Probe Match', AccountId = parent,
                Email = 'selected.match@example.invalid', ReportsToId = e.Id);
            Contact s = new Contact(FirstName = 'Sibling', LastName = 'Probe Miss', AccountId = parent,
                Email = 'sibling.miss@example.invalid');
            insert new List<Contact>{c, s};
            child = c.Id;
            sibling = s.Id;
            elsewhere = e.Id;
            names.put(parent, 'parent');
            names.put(other, 'other');
            names.put(child, 'child');
            names.put(sibling, 'sibling');
            names.put(elsewhere, 'elsewhere');
        }
    }

    public abstract class Probe {
        public abstract Object observe(Seed s);
    }

    // owner, then the viewer before, during and after a manual AccountShare
    // on the shared parent.
    public static Map<String, Object> lifecycle(Probe p, Seed s, User viewer, String level) {
        Map<String, Object> obs = new Map<String, Object>();
        obs.put('owner', guarded(p, s));
        System.runAs(viewer) {
            obs.put('unshared', guarded(p, s));
        }
        AccountShare share = grant(s.parent, viewer.Id, level);
        System.runAs(viewer) {
            obs.put('shared', guarded(p, s));
        }
        delete share;
        System.runAs(viewer) {
            obs.put('revoked', guarded(p, s));
        }
        return obs;
    }

    public static Object guarded(Probe p, Seed s) {
        try {
            return p.observe(s);
        } catch (Exception e) {
            return 'EXCEPTION ' + e.getTypeName() + ': ' + e.getMessage();
        }
    }

    public static void report(String method, Object observations) {
        System.assert(false, 'OBSERVED|' + method + '|' + JSON.serialize(observations));
    }
}
