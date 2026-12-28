@IsTest private without sharing class PortalGrants {
    static void probe(String profile){
        JgKit.people(profile);
        Id who=JgKit.us.get('portal').Id;
        User u=[SELECT UserType,UserRoleId,Contact.AccountId FROM User WHERE Id=:who WITH SYSTEM_MODE];
        String s=u.UserType;
        if(u.UserRoleId!=null){
            UserRole r=[SELECT PortalType,PortalRole,PortalAccountId FROM UserRole WHERE Id=:u.UserRoleId WITH SYSTEM_MODE];
            s+='|'+r.PortalType+'|'+r.PortalRole+'|'+(r.PortalAccountId==u.Contact.AccountId);
            List<String> kinds=new List<String>();
            for(Group g:[SELECT Type FROM Group WHERE RelatedId=:u.UserRoleId WITH SYSTEM_MODE]) kinds.add(g.Type);
            kinds.sort();
            s+='|'+String.join(kinds,',');
        }else s+='|no role';
        Account a=new Account(Name='Away');
        insert as system a;
        Database.SaveResult sr=Database.insert(new AccountTeamMember(AccountId=a.Id,UserId=who,TeamMemberRole='Account Manager'),false,AccessLevel.SYSTEM_MODE);
        s+='|'+(sr.isSuccess()?'ok':String.valueOf(sr.getErrors()[0].getStatusCode()));
        System.assert(false,s);
    }
    @IsTest static void community(){probe('Customer Community User');}
    @IsTest static void login(){probe('Customer Community Login User');}
    @IsTest static void plus(){probe('Customer Community Plus User');}
    @IsTest static void partner(){probe('Partner Community User');}
    @IsTest static void identity(){probe('External Identity User');}
    @IsTest static void highVolume(){probe('High Volume Customer Portal User');}
}
