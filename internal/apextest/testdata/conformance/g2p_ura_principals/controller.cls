public without sharing class G2UraPrincipal50 { public String getObservation() {
User subject=[SELECT Id FROM User WHERE LastName='G2Ura Principal' AND IsActive=false LIMIT 1];
Id recordId=[SELECT Id FROM Case WHERE Subject='G2Ura Principal Case' LIMIT 1].Id;
List<String> entries=new List<String>();
for(Id actor: new List<Id>{subject.Id,UserInfo.getUserId()}) {
    List<UserRecordAccess> found=[SELECT RecordId,HasReadAccess,HasEditAccess,HasTransferAccess FROM UserRecordAccess
       WHERE RecordId=:recordId AND UserId=:actor];
    String value=String.valueOf(found.size());
    for(UserRecordAccess item:found) value+='/'+item.HasReadAccess+'/'+item.HasEditAccess+'/'+item.HasTransferAccess;
    entries.add(value);
}
return String.join(entries,','); } }
