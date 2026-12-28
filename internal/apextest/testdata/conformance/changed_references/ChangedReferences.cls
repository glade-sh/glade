@IsTest private with sharing class ChangedReferences {
    private static String status(Database.SaveResult result) {
        return result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    private static void probe(Boolean upserting, Boolean asUser) {
        OwnerLab.setup(false);
        User reader=OwnerLab.who('outside');
        Id other=OwnerLab.who('unshared').Id;
        List<Parcel__c> parents=new List<Parcel__c>{
            new Parcel__c(Name='Foreign',OwnerId=other),
            new Parcel__c(Name='Other',OwnerId=other),
            new Parcel__c(Name='Own',OwnerId=reader.Id)
        };
        insert as system parents;
        List<Link__c> links=new List<Link__c>();
        for(Integer i=0;i<7;i++){
            links.add(new Link__c(Name='Old', OwnerId=reader.Id, Parcel__c=i==6?null:parents[i==5?2:0].Id));
        }
        insert as system links;
        String result='';
        System.runAs(reader){
            result+='seen='+[SELECT count() FROM Parcel__c WITH SYSTEM_MODE];
            List<Link__c> changes=new List<Link__c>();
            for(Integer i=0;i<links.size();i++){
                Link__c change=new Link__c(Id=links[i].Id,Name='New');
                if(i==1) change.Parcel__c=parents[0].Id;
                if(i==2) change.put('Parcel__c',parents[1].Id);
                if(i==3) change.Parcel__c=null;
                if(i==4) change.Parcel__c=parents[2].Id;
                if(i>=5) change.Parcel__c=parents[0].Id;
                changes.add(change);
            }
            AccessLevel mode=asUser?AccessLevel.USER_MODE:AccessLevel.SYSTEM_MODE;
            if(upserting){
                changes.add(new Link__c(Name='New',Parcel__c=parents[0].Id));
                changes.add(new Link__c(Name='New',Parcel__c=parents[2].Id));
                for(Database.UpsertResult r:Database.upsert(changes,false,mode)){
                    result+='|'+(r.isSuccess()?(r.isCreated()?'created':'updated'):String.valueOf(r.getErrors()[0].getStatusCode()));
                }
            }else{
                for(Database.SaveResult r:Database.update(changes,false,mode)) result+='|'+status(r);
            }
        }
        result+='|saved='+[SELECT count() FROM Link__c WHERE Name='New' WITH SYSTEM_MODE];
        System.assert(false,result);
    }
    @IsTest static void updateSystem(){probe(false,false);}
    @IsTest static void updateUser(){probe(false,true);}
    @IsTest static void upsertSystem(){probe(true,false);}
    @IsTest static void upsertUser(){probe(true,true);}
}
