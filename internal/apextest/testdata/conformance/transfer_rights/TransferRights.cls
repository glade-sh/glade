@IsTest private with sharing class TransferRights {
    @IsTest static void account(){check('Account');}
    @IsTest static void contact(){check('Contact');}
    @IsTest static void opportunity(){check('Opportunity');}
    @IsTest static void lead(){check('Lead');}
    @IsTest static void ticket(){check('Case');}
    @IsTest static void parcel(){check('Parcel__c');}
    @IsTest static void link(){check('Link__c');}
    static void check(String kind){
        OwnerLab.setup(false);
        User reader=OwnerLab.who('outside');
        Id owner=OwnerLab.who('unshared').Id;
        Id third=OwnerLab.who('direct').Id;
        Account parent=new Account(Name='Parent',OwnerId=owner);
        insert as system parent;
        List<SObject> records=new List<SObject>();
        for(Integer i=0;i<5;i++){
            SObject row;
            if(kind=='Account') row=new Account(Name='Source');
            else if(kind=='Contact') row=new Contact(LastName='Source',AccountId=parent.Id);
            else if(kind=='Opportunity') row=new Opportunity(Name='Source',StageName='Prospecting',CloseDate=Date.today(),AccountId=parent.Id);
            else if(kind=='Case') row=new Case(Subject='Source',Status='New',Origin='Phone');
            else if(kind=='Lead') row=new Lead(LastName='Source',Company='Sample');
            else if(kind=='Link__c') row=new Link__c(Name='Source');
            else row=new Parcel__c(Name='Source');
            row.put('OwnerId',owner);
            records.add(row);
        }
        insert as system records;
        String result='';
        Set<Id> ids=new Map<Id,SObject>(records).keySet();
        System.runAs(reader){
            result+='seen='+Database.countQuery('SELECT COUNT() FROM '+kind+' WHERE Id IN :ids WITH SYSTEM_MODE');
            for(Integer i=0;i<5;i++){
                SObject change=records[i].getSObjectType().newSObject(records[i].Id);
                if(i!=0) change.put('OwnerId',i==2?third:reader.Id);
                if(i==0||i==3) change.put(kind.endsWith('__c')?'Name':'Description','Changed');
                try{
                    if(i==4){update as user change;}else{update as system change;}
                    result+='|ok';
                }catch(DmlException e){result+='|'+e.getDmlStatusCode(0);}
                catch(Exception e){result+='|'+e.getTypeName();}
            }
        }
        Id readerId=reader.Id;
        result+='|mine='+Database.countQuery('SELECT COUNT() FROM '+kind+' WHERE OwnerId=:readerId AND Id IN :ids WITH SYSTEM_MODE');
        System.assert(false,result);
    }
}
