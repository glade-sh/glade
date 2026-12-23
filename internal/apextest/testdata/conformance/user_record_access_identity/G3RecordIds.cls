@isTest private class G3RecordIds {
 @isTest static void probe(){
        String groupName='M01_FieldEdit';String currentCase='identity';String probeId='recordAccess';Boolean direct=false;
        Profile minimum=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' AND UserLicense.Name='Salesforce' WITH SYSTEM_MODE];
        PermissionSetGroup groupRow=[SELECT Id FROM PermissionSetGroup WHERE DeveloperName=:groupName WITH SYSTEM_MODE];
        User actor=new User(ProfileId=minimum.Id,Alias='muteU',LastName='Synthetic Muting',Username='mute-observe@example.invalid',Email='mute@example.invalid',TimeZoneSidKey='GMT',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',UserRoleId=null);
        User admin=[SELECT Id FROM User WHERE Id=:UserInfo.getUserId() WITH SYSTEM_MODE];
        System.runAs(admin){
            insert as system actor;
            if(direct){
                PermissionSet grant=[SELECT Id FROM PermissionSet WHERE Name='MuteDirect' AND IsOwnedByProfile=false WITH SYSTEM_MODE];
                insert as system new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetId=grant.Id);
            }
            insert as system new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetGroupId=groupRow.Id);
        }
        List<SynthMute__c> records=new List<SynthMute__c>{new SynthMute__c(Name='Synthetic own',OwnerId=actor.Id,Other__c='synthetic-own'),new SynthMute__c(Name='Synthetic other',OwnerId=admin.Id,Other__c='synthetic-other')};
        insert as system records;
        Id ownRecord=records[0].Id;Id otherRecord=records[1].Id;

        List<Object> observed=new List<Object>();
        System.runAs(actor){sample(actor.Id,otherRecord,observed);}
        sample(admin.Id,otherRecord,observed);
        sample(actor.Id,otherRecord,observed);
        System.assert(false,'IDOBS|'+JSON.serialize(observed));
 }
 private static void sample(Id uid,Id rid,List<Object> observed){
   for(String fields:new List<String>{'RecordId,HasReadAccess','Id,RecordId,HasReadAccess'}){
      try{
        List<SObject> found=Database.query('SELECT '+fields+' FROM UserRecordAccess WHERE UserId=:uid AND RecordId=:rid WITH SYSTEM_MODE');
        if(found.size()!=1){observed.add('count='+found.size());continue;}
        SObject row=found[0];
        observed.add(new List<Object>{row.Id==rid,row.get('RecordId')==rid,row.get('HasReadAccess')});
      } catch(Exception ex){observed.add(ex.getTypeName()+': '+ex.getMessage());}
   }
 }
}
