@IsTest private without sharing class RoleLinks {
    static void probe(String profile){
        JgKit.people(profile);
        User first=JgKit.us.get('portal');
        Id who=first.Id;
        User u=[SELECT UserRoleId,Contact.AccountId FROM User WHERE Id=:who WITH SYSTEM_MODE];
        Id home=u.Contact.AccountId;
        Account away=new Account(Name='Another');
        insert as system away;
        List<Contact> contacts=new List<Contact>{new Contact(LastName='Second',AccountId=home),new Contact(LastName='Third',AccountId=away.Id)};
        insert as system contacts;
        List<User> more=new List<User>();
        for(Integer i=0;i<2;i++){
            User nextUser=first.clone(false,false,false,false);
            nextUser.Username='extra'+i+first.Username;
            nextUser.ContactId=contacts[i].Id;
            nextUser.UserRoleId=null;
            more.add(nextUser);
        }
        System.runAs(new User(Id=UserInfo.getUserId())){insert as system more;}
        Map<Id,User> users=new Map<Id,User>([SELECT Id,UserRoleId FROM User WHERE Id IN :more WITH SYSTEM_MODE]);
        UserRole role=[SELECT Name,PortalAccountId FROM UserRole WHERE Id=:u.UserRoleId WITH SYSTEM_MODE];
        String s='contact='+(home!=null)+'|empty='+(role.PortalAccountId==null)+'|account='+(role.PortalAccountId==home);
        s+='|same='+(u.UserRoleId==users.get(more[0].Id).UserRoleId)+'|other='+(u.UserRoleId==users.get(more[1].Id).UserRoleId);
        s+='|customer='+(role.Name=='home Customer User')+'|partner='+(role.Name=='home Partner User');
        System.assert(false,s);
    }
    @IsTest static void plus(){probe('Customer Community Plus User');}
    @IsTest static void partner(){probe('Partner Community User');}
}
