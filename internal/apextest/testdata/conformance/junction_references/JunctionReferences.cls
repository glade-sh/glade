@IsTest private with sharing class JunctionReferences {
    private static String status(Database.SaveResult result) {
        return result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    private static void probe(Boolean upserting, Boolean asUser) {
        OwnerLab.setup(false);
        User reader=OwnerLab.who('outside');
        Id other=OwnerLab.who('unshared').Id;
        List<Destination__c> parents=new List<Destination__c>{
            new Destination__c(Name='Foreign',OwnerId=other),
            new Destination__c(Name='Other',OwnerId=other),
            new Destination__c(Name='Own',OwnerId=reader.Id)
        };
        insert as system parents;
        Parcel__c first=new Parcel__c(Name='First',OwnerId=reader.Id);
        Link__c second=new Link__c(Name='Second',OwnerId=reader.Id);
        insert as system first;
        insert as system second;
        List<Line__c> links=new List<Line__c>();
        for(Integer i=0;i<7;i++){
            links.add(new Line__c(Name='Old',Parcel__c=first.Id,Link__c=second.Id, Destination__c=i==6?null:parents[i==5?2:0].Id));
        }
        insert as system links;
        String result='';
        System.runAs(reader){
            result+='seen='+[SELECT count() FROM Destination__c WITH SYSTEM_MODE];
            List<Line__c> changes=new List<Line__c>();
            for(Integer i=0;i<links.size();i++){
                Line__c change=new Line__c(Id=links[i].Id,Name='New');
                if(i==1) change.Destination__c=parents[0].Id;
                if(i==2) change.put('Destination__c',parents[1].Id);
                if(i==3) change.Destination__c=null;
                if(i==4) change.Destination__c=parents[2].Id;
                if(i>=5) change.Destination__c=parents[0].Id;
                changes.add(change);
            }
            AccessLevel mode=asUser?AccessLevel.USER_MODE:AccessLevel.SYSTEM_MODE;
            if(upserting){
                changes.add(new Line__c(Name='New',Parcel__c=first.Id,Link__c=second.Id,Destination__c=parents[0].Id));
                changes.add(new Line__c(Name='New',Parcel__c=first.Id,Link__c=second.Id,Destination__c=parents[2].Id));
                for(Database.UpsertResult r:Database.upsert(changes,false,mode)){
                    result+='|'+(r.isSuccess()?(r.isCreated()?'created':'updated'):String.valueOf(r.getErrors()[0].getStatusCode()));
                }
            }else{
                for(Database.SaveResult r:Database.update(changes,false,mode)) result+='|'+status(r);
            }
        }
        result+='|saved='+[SELECT count() FROM Line__c WHERE Name='New' WITH SYSTEM_MODE];
        System.assert(false,result);
    }
    @IsTest static void updateSystem(){probe(false,false);}
    @IsTest static void updateUser(){probe(false,true);}
    @IsTest static void upsertSystem(){probe(true,false);}
    @IsTest static void upsertUser(){probe(true,true);}
}
