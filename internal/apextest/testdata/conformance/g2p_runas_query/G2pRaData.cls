public without sharing class G2pRaData {
    public static User actor;
    public static User peer;
    public static Id queueId;
    public static Map<String, Id> rows = new Map<String, Id>();

    // Seeds six private rows: A and F owned by the running administrator,
    // B owned by the actor, C shared to the actor manually, D owned by a
    // user in a subordinate role, E owned by a queue the actor belongs to.
    public static void seed() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        UserRole top = new UserRole(Name = 'G2p RunAs Top', DeveloperName = 'G2pRaTop');
        insert top;
        UserRole sub = new UserRole(Name = 'G2p RunAs Sub', DeveloperName = 'G2pRaSub', ParentRoleId = top.Id);
        insert sub;
        actor = makeUser(profile.Id, 'g2pact', top.Id);
        peer = makeUser(profile.Id, 'g2ppeer', sub.Id);
        insert new List<User>{actor, peer};
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name = 'G2pRaRead'];
        insert new List<PermissionSetAssignment>{
            new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = access.Id),
            new PermissionSetAssignment(AssigneeId = peer.Id, PermissionSetId = access.Id)
        };
        Group queue = new Group(Name = 'G2p RunAs Queue', DeveloperName = 'G2pRaQueue', Type = 'Queue');
        insert queue;
        queueId = queue.Id;
        insert new QueueSobject(QueueId = queue.Id, SobjectType = 'G2pRaPriv__c');
        insert new GroupMember(GroupId = queue.Id, UserOrGroupId = actor.Id);
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<G2pRaPriv__c> base = new List<G2pRaPriv__c>{
                new G2pRaPriv__c(Name = 'A hidden', Num__c = 1, Grp__c = 'x'),
                new G2pRaPriv__c(Name = 'B owned', Num__c = 2, Grp__c = 'x', OwnerId = actor.Id),
                new G2pRaPriv__c(Name = 'C manual', Num__c = 3, Grp__c = 'y'),
                new G2pRaPriv__c(Name = 'D hier', Num__c = 4, Grp__c = 'y', OwnerId = peer.Id),
                new G2pRaPriv__c(Name = 'E queue', Num__c = 5, Grp__c = 'z', OwnerId = queue.Id),
                new G2pRaPriv__c(Name = 'F hidden', Num__c = 6, Grp__c = 'z')
            };
            insert base;
            for (G2pRaPriv__c r : base) {
                rows.put(r.Name, r.Id);
            }
            base[1].Parent__c = base[0].Id;
            base[2].Parent__c = base[1].Id;
            update new List<G2pRaPriv__c>{base[1], base[2]};
            insert new G2pRaPriv__Share(ParentId = base[2].Id, UserOrGroupId = actor.Id, AccessLevel = 'Read', RowCause = 'Manual');
            List<G2pRaKid__c> kids = new List<G2pRaKid__c>{
                new G2pRaKid__c(Name = 'K1 mine on B', Priv__c = base[1].Id, OwnerId = actor.Id),
                new G2pRaKid__c(Name = 'K2 hidden on B', Priv__c = base[1].Id),
                new G2pRaKid__c(Name = 'K3 mine on A', Priv__c = base[0].Id, OwnerId = actor.Id),
                new G2pRaKid__c(Name = 'K4 hidden on F', Priv__c = base[5].Id)
            };
            insert kids;
        }
    }

    static User makeUser(Id profileId, String alias, Id roleId) {
        return new User(Alias = alias, Email = alias + '@example.invalid', LastName = alias,
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US',
            TimeZoneSidKey = 'America/Los_Angeles', ProfileId = profileId, UserRoleId = roleId,
            Username = alias + '.' + UserInfo.getOrganizationId() + '@example.invalid');
    }

    public static String names(List<SObject> records) {
        List<String> out = new List<String>();
        for (SObject r : records) {
            out.add((String) r.get('Name'));
        }
        return String.join(out, ',');
    }

    public static void report(Map<String, Object> result) {
        System.assert(false, 'G2P|' + JSON.serialize(result));
    }
}
