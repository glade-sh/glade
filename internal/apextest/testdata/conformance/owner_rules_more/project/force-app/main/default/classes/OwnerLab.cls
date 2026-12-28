@IsTest public without sharing class OwnerLab {
    static Map<String,User> people=new Map<String,User>();
    static Map<String,Id> groups=new Map<String,Id>();
    static Map<String,Id> roles=new Map<String,Id>();
    static User make(String key,Id profileId,Id roleId){
        String uniquePart=String.valueOf(Crypto.getRandomLong());
        User u=new User(ProfileId=profileId,LastName=key,Alias=key.left(7),Email='reader@example.invalid',Username=key+uniquePart+'@example.invalid',TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',LanguageLocaleKey='en_US',EmailEncodingKey='UTF-8',UserRoleId=roleId);
        people.put(key,u); return u;
    }
    static GroupMember member(String groupKey,Id who){return new GroupMember(GroupId=groups.get(groupKey),UserOrGroupId=who);}
    public static void setup(Boolean wantPortal){
        User admin=[SELECT Id,UserRoleId FROM User WHERE Id=:UserInfo.getUserId() WITH SYSTEM_MODE];
        for(UserRole role:[SELECT Id,DeveloperName FROM UserRole WITH SYSTEM_MODE]) roles.put(role.DeveloperName,role.Id);
        for(Group grp:[SELECT Id,DeveloperName FROM Group WHERE Type IN ('Regular','Queue') WITH SYSTEM_MODE]) groups.put(grp.DeveloperName,grp.Id);
        Id profileId=[SELECT Id FROM Profile WHERE Name='Standard User' WITH SYSTEM_MODE LIMIT 1].Id;
        System.runAs(admin){
            if(wantPortal && admin.UserRoleId==null){admin.UserRoleId=roles.get('SourceLead'); update as system admin;}
            for(String k:new List<String>{'direct','unshared','readGroup','editGroup','tree','outside'}) make(k,profileId,roles.get(k));
            Database.insert(people.values(),AccessLevel.SYSTEM_MODE);
            List<GroupMember> membership=new List<GroupMember>{
                member('SourceSet',people.get('direct').Id),
                member('ReaderSet',people.get('readGroup').Id),
                member('EditorSet',people.get('editGroup').Id),member('TreeSet',people.get('tree').Id)};
            insert as system membership;
            Id permission=[SELECT Id FROM PermissionSet WHERE Name='RecordEditor' WITH SYSTEM_MODE LIMIT 1].Id;
            List<PermissionSetAssignment> assignments=new List<PermissionSetAssignment>();
            for(User person:people.values()) assignments.add(new PermissionSetAssignment(AssigneeId=person.Id,PermissionSetId=permission));
            insert as system assignments;
        }
        if(wantPortal) { System.runAs(admin) {
            Account home=new Account(Name='Home'); insert as system home;
            Contact c=new Contact(LastName='External',AccountId=home.Id); insert as system c;
            User partner=make('external',[SELECT Id FROM Profile WHERE Name='Customer Community Plus User' WITH SYSTEM_MODE LIMIT 1].Id,null);
            partner.ContactId=c.Id; insert as system partner;
        } }
    }
    public static User who(String k){return people.get(k);}
    public static Id queueId(){return groups.get('HeldQueue');}
    public static String joinQueue(){
        try{
            System.runAs(new User(Id=UserInfo.getUserId())){
                GroupMember m=member('SourceSet',queueId()); insert as system m;
            }
            return 'ok';
        }catch(DmlException e){return String.valueOf(e.getDmlStatusCode(0));}
    }
}
