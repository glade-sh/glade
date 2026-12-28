@IsTest private without sharing class SharedPaths {
    @IsTest static void member(){check('Customer Community User');}
    @IsTest static void outside(){check('Customer Community Plus User');}
    static void check(String profile){
        JgKit.people(profile);
        Id who=JgKit.us.get('portal').Id;
        Id home=[SELECT Contact.AccountId FROM User WHERE Id=:who WITH SYSTEM_MODE].Contact.AccountId;
        Account away=new Account(Name='Other'); insert as system away;
        JgGG__c a=new JgGG__c(Name='A',Home__c=home);
        JgGG__c b=new JgGG__c(Name='B',Home__c=away.Id);
        JgGG__c c=new JgGG__c(Name='C');
        insert as system new List<JgGG__c>{a,b,c};
        List<JgNO__c> rows=new List<JgNO__c>{new JgNO__c(Name='one',Parent__c=a.Id),new JgNO__c(Name='two',Parent__c=b.Id),new JgNO__c(Name='three',Parent__c=c.Id),new JgNO__c(Name='four')};
        insert as system rows;
        List<Id> ids=new List<Id>();
        for(JgNO__c row:rows) ids.add(row.Id);
        String result='';
        for(Integer i=0;i<2;i++){
            System.runAs(JgKit.us.get('portal')){
                Set<Id> found=JgSee.hits('JgNO__c',ids);
                result+=JgSee.hits('JgGG__c',new List<Id>{a.Id,b.Id,c.Id}).size()+'|';
                for(Id key:ids) result+=found.contains(key)?'y':'n';
            }
            if(i==0){
                a.Home__c=null;
                b.Home__c=home;
                update as system new List<JgGG__c>{a,b};
            }
        }
        System.assert(false,result);
    }
}
