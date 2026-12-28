@IsTest private with sharing class RightsTest {
    static String change(SObject record,Integer mode){
        try{
            if(mode==0){update record;}
            else if(mode==1){update as system record;}
            else{update as user record;}
            return 'ok';
        }catch(DmlException ex){return String.valueOf(ex.getDmlStatusCode(0));}
        catch(Exception ex){return ex.getTypeName();}
    }
    static String move(String typ,String grant){
        OwnerLab.setup(false);
        User reader=OwnerLab.who(grant=='read'?'readGroup':'editGroup');
        Id owner=OwnerLab.who(grant=='rule'||grant=='read'?'direct':'unshared').Id;
        List<SObject> rows=new List<SObject>();
        for(Integer i=0;i<3;i++){
            SObject row;
            if(typ=='Account') row=new Account(Name='Source');
            else if(typ=='Case') row=new Case(Subject='Source',Status='New',Origin='Phone');
            else if(typ=='Lead') row=new Lead(LastName='Source',Company='Sample');
            else row=new Parcel__c(Name='Source');
            row.put('OwnerId',owner); rows.add(row);
        }
        insert as system rows;
        if(grant=='manual'){
            List<SObject> shares=new List<SObject>();
            for(SObject row:rows){
                if(typ=='Account') shares.add(new AccountShare(AccountId=row.Id,UserOrGroupId=reader.Id,AccountAccessLevel='Edit',OpportunityAccessLevel='None',CaseAccessLevel='None',ContactAccessLevel='None'));
                else if(typ=='Case') shares.add(new CaseShare(CaseId=row.Id,UserOrGroupId=reader.Id,CaseAccessLevel='Edit'));
                else if(typ=='Lead') shares.add(new LeadShare(LeadId=row.Id,UserOrGroupId=reader.Id,LeadAccessLevel='Edit'));
                else shares.add(new Parcel__Share(ParentId=row.Id,UserOrGroupId=reader.Id,AccessLevel='Edit'));
            }
            insert as system shares;
        }
        String result='';
        System.runAs(reader){
            for(Integer i=0;i<3;i++){
                SObject row=rows[i].getSObjectType().newSObject(rows[i].Id);
                row.put(typ=='Parcel__c'?'Name':'Description','Changed');
                result+='|'+change(row,i);
                row=rows[i].getSObjectType().newSObject(rows[i].Id);
                row.put('OwnerId',reader.Id);
                result+='/'+change(row,i);
            }
        }
        return result;
    }
    @IsTest static void ruleCase(){System.assert(false,move('Case','rule'));}
    @IsTest static void manualCase(){System.assert(false,move('Case','manual'));}
    @IsTest static void readCase(){System.assert(false,move('Case','read'));}
    @IsTest static void noneCase(){System.assert(false,move('Case','none'));}
    @IsTest static void ruleAccount(){System.assert(false,move('Account','rule'));}
    @IsTest static void manualAccount(){System.assert(false,move('Account','manual'));}
    @IsTest static void readAccount(){System.assert(false,move('Account','read'));}
    @IsTest static void noneAccount(){System.assert(false,move('Account','none'));}
    @IsTest static void ruleLead(){System.assert(false,move('Lead','rule'));}
    @IsTest static void manualLead(){System.assert(false,move('Lead','manual'));}
    @IsTest static void readLead(){System.assert(false,move('Lead','read'));}
    @IsTest static void noneLead(){System.assert(false,move('Lead','none'));}
    @IsTest static void ruleParcel(){System.assert(false,move('Parcel__c','rule'));}
    @IsTest static void manualParcel(){System.assert(false,move('Parcel__c','manual'));}
    @IsTest static void readParcel(){System.assert(false,move('Parcel__c','read'));}
    @IsTest static void noneParcel(){System.assert(false,move('Parcel__c','none'));}
    static String children(String key){
        OwnerLab.setup(false);
        Id other=OwnerLab.who('unshared').Id;
        Account a=new Account(Name='Parent',OwnerId=OwnerLab.who('direct').Id); insert as system a;
        Opportunity op=new Opportunity(Name='Other',OwnerId=other,StageName='Prospecting',CloseDate=Date.today(),AccountId=a.Id); insert as system op;
        Case cs=new Case(Subject='Other',Status='New',Origin='Phone',OwnerId=other,AccountId=a.Id); insert as system cs;
        Contact co=new Contact(LastName='Other',OwnerId=other,AccountId=a.Id); insert as system co;
        Id aid=a.Id;
        String result='';
        System.runAs(OwnerLab.who(key)){
            try{
                result+='|'+[SELECT Id FROM Opportunity WHERE AccountId=:aid].size()+
                    ''+[SELECT Id FROM Case WHERE AccountId=:aid].size()+
                    ''+[SELECT Id FROM Contact WHERE AccountId=:aid].size();
                List<Account> parents=[SELECT Id,(SELECT Id FROM Opportunities LIMIT 1),(SELECT Id FROM Cases LIMIT 1),(SELECT Id FROM Contacts LIMIT 1) FROM Account WHERE Id=:aid];
                result+='/'+parents.size();
                for(Account parent:parents) result+=':'+parent.Opportunities.size()+''+parent.Cases.size()+''+parent.Contacts.size();
            }catch(Exception ex){result+='!'+ex.getTypeName();}
            try{
                result+='|'+[SELECT Id FROM Opportunity WHERE AccountId=:aid WITH SYSTEM_MODE].size()+
                    ''+[SELECT Id FROM Case WHERE AccountId=:aid WITH SYSTEM_MODE].size()+
                    ''+[SELECT Id FROM Contact WHERE AccountId=:aid WITH SYSTEM_MODE].size();
                List<Account> parents=[SELECT Id,(SELECT Id FROM Opportunities LIMIT 1),(SELECT Id FROM Cases LIMIT 1),(SELECT Id FROM Contacts LIMIT 1) FROM Account WHERE Id=:aid WITH SYSTEM_MODE];
                result+='/'+parents.size();
                for(Account parent:parents) result+=':'+parent.Opportunities.size()+''+parent.Cases.size()+''+parent.Contacts.size();
            }catch(Exception ex){result+='!'+ex.getTypeName();}
            try{
                result+='|'+[SELECT Id FROM Opportunity WHERE AccountId=:aid WITH USER_MODE].size()+
                    ''+[SELECT Id FROM Case WHERE AccountId=:aid WITH USER_MODE].size()+
                    ''+[SELECT Id FROM Contact WHERE AccountId=:aid WITH USER_MODE].size();
                List<Account> parents=[SELECT Id,(SELECT Id FROM Opportunities LIMIT 1),(SELECT Id FROM Cases LIMIT 1),(SELECT Id FROM Contacts LIMIT 1) FROM Account WHERE Id=:aid WITH USER_MODE];
                result+='/'+parents.size();
                for(Account parent:parents) result+=':'+parent.Opportunities.size()+''+parent.Cases.size()+''+parent.Contacts.size();
            }catch(Exception ex){result+='!'+ex.getTypeName();}
        }
        return result;
    }
    @IsTest static void childGrant(){System.assert(false,children('readGroup'));}
    @IsTest static void childOutside(){System.assert(false,children('outside'));}
    @IsTest static void childOwner(){System.assert(false,children('unshared'));}
    static String queueCase(Boolean nested){
        OwnerLab.setup(false);
        String result=nested?OwnerLab.joinQueue():'outside';
        Case held=new Case(OwnerId=OwnerLab.queueId(),Status='New',Origin='Phone',Subject='Held'); insert as system held;
        Id target=held.Id;
        for(String k:new List<String>{'readGroup','tree','outside'}){
            System.runAs(OwnerLab.who(k)){
                result+='|'+[SELECT COUNT() FROM Case WHERE Id=:target]+''+[SELECT COUNT() FROM Case WHERE Id=:target WITH SYSTEM_MODE]+''+[SELECT COUNT() FROM Case WHERE Id=:target WITH USER_MODE];
            }
        }
        return result;
    }
    @IsTest static void nestedQueue(){System.assert(false,queueCase(true));}
    @IsTest static void outsideQueue(){System.assert(false,queueCase(false));}
    static String refs(Boolean detail,Boolean visible){
        OwnerLab.setup(false);
        User reader=OwnerLab.who('outside');
        Parcel__c parent=new Parcel__c(Name='Source',OwnerId=visible?reader.Id:OwnerLab.who('unshared').Id);
        insert as system parent;
        String result='';
        System.runAs(reader){
            result+=''+[SELECT Id FROM Parcel__c WHERE Id=:parent.Id WITH SYSTEM_MODE].size();
            for(Integer i=0;i<2;i++){
                SObject item;
                if(detail) item=new Line__c(Name='Sample',Parcel__c=parent.Id);
                else item=new Link__c(Name='Sample',Parcel__c=parent.Id);
                try{
                    Database.UpsertResult sr=Database.upsert(item,i==0,AccessLevel.SYSTEM_MODE);
                    result+='|'+(sr.isSuccess()?'ok':String.valueOf(sr.getErrors()[0].getStatusCode()));
                }catch(DmlException ex){result+='|throw:'+ex.getDmlStatusCode(0);}
                catch(Exception ex){result+='|'+ex.getTypeName();}
            }
        }
        return result;
    }
    @IsTest static void detailHidden(){System.assert(false,refs(true,false));}
    @IsTest static void lookupHidden(){System.assert(false,refs(false,false));}
    @IsTest static void detailVisible(){System.assertEquals('1|ok|ok',refs(true,true));}
    @IsTest static void lookupVisible(){System.assertEquals('1|ok|ok',refs(false,true));}
}
