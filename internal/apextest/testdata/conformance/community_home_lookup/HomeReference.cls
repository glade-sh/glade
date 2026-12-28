@IsTest private with sharing class HomeReference {
    static void observe(Boolean shortened) {
        User admin = [SELECT Id,UserRoleId FROM User WHERE Id=:UserInfo.getUserId()];
        if (admin.UserRoleId == null) {
            admin.UserRoleId = [SELECT Id FROM UserRole WHERE DeveloperName='JgTop' LIMIT 1].Id;
            update as system admin;
        }
        Account home = new Account(Name='Home');
        Account away = new Account(Name='Away');
        Contact member = new Contact(LastName='Member');
        System.runAs(admin) {
            insert as system new List<Account>{home,away};
            member.AccountId = home.Id;
            insert as system member;
        }
        String key = String.valueOf(member.Id);
        if (shortened) key = key.left(15);
        String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Customer Community User' LIMIT 1].Id,
            Username=address, Email=address, LastName='Member', Alias='member', ContactId=key,
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert as system actor;
        System.runAs(actor) {
            Integer hits = [SELECT count() FROM Account WHERE Id=:home.Id WITH SYSTEM_MODE];
            String answer = 'read='+hits;
            for (Database.SaveResult r : Database.insert(new List<JgGG__c>{
                    new JgGG__c(Name='Home',Home__c=home.Id),
                    new JgGG__c(Name='Away',Home__c=away.Id),
                    new JgGG__c(Name='None')}, false, AccessLevel.SYSTEM_MODE)) {
                answer += r.isSuccess() ? '/ok' : '/'+r.getErrors()[0].getStatusCode();
            }
            System.assert(false, answer);
        }
    }
    @IsTest static void shortKey() { observe(true); }
    @IsTest static void longKey() { observe(false); }
}
