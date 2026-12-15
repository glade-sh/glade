@IsTest private class __CLASS_NAME__ {
    @IsTest static void crud() {
Profile p=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
            User u=new User(ProfileId=p.Id,Username='g2p.'+UserInfo.getOrganizationId()+'.'+String.valueOf(Datetime.now().getTime())+'@example.invalid',Alias='g2pdml',Email='g2p@example.invalid',LastName='Gate',TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
            insert u;

            System.runAs(u) {
                G2PWrite__c draft=new G2PWrite__c(Name='gate');

                List<SObject> records=new List<SObject>{G2PDmlTools.draft('Populated'),draft};
                Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows(); String val;
                try {val=G2PDmlTools.describeResults(Database.insert(records,false,AccessLevel.USER_MODE));} catch(Exception issue){val=issue.getTypeName()+':'+issue.getMessage();}
                System.assert(false,'G2P|'+val+G2PDmlTools.delta(st,rows)+'|id='+String.valueOf(draft.Id!=null));
            }
                }
    @IsTest static void fls() {
Profile p=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
            User u=new User(ProfileId=p.Id,Username='g2p.'+UserInfo.getOrganizationId()+'.'+String.valueOf(Datetime.now().getTime())+'@example.invalid',Alias='g2pdml',Email='g2p@example.invalid',LastName='Gate',TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
            insert u;
            insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='G2PWriteAccess' LIMIT 1].Id);
            System.runAs(u) {
                G2PWrite__c draft=new G2PWrite__c(Name='gate');
                draft.Hidden__c='gate';
                List<SObject> records=new List<SObject>{G2PDmlTools.draft('Populated'),draft};
                Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows(); String val;
                try {val=G2PDmlTools.describeResults(Database.insert(records,false,AccessLevel.USER_MODE));} catch(Exception issue){val=issue.getTypeName()+':'+issue.getMessage();}
                System.assert(false,'G2P|'+val+G2PDmlTools.delta(st,rows)+'|id='+String.valueOf(draft.Id!=null));
            }
                }
    @IsTest static void granted() {
Profile p=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
            User u=new User(ProfileId=p.Id,Username='g2p.'+UserInfo.getOrganizationId()+'.'+String.valueOf(Datetime.now().getTime())+'@example.invalid',Alias='g2pdml',Email='g2p@example.invalid',LastName='Gate',TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
            insert u;
            insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='G2PWriteAccess' LIMIT 1].Id);
            System.runAs(u) {
                G2PWrite__c draft=new G2PWrite__c(Name='gate');

                List<SObject> records=new List<SObject>{G2PDmlTools.draft('Populated'),draft};
                Integer st=Limits.getDmlStatements(),rows=Limits.getDmlRows(); String val;
                try {val=G2PDmlTools.describeResults(Database.insert(records,false,AccessLevel.USER_MODE));} catch(Exception issue){val=issue.getTypeName()+':'+issue.getMessage();}
                System.assert(false,'G2P|'+val+G2PDmlTools.delta(st,rows)+'|id='+String.valueOf(draft.Id!=null));
            }
                }
}
