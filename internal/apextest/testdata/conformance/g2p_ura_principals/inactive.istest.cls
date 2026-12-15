@IsTest private class G2UraTests50 {
@IsTest static void inactiveRow() {
User subject=new User(Alias='g2ura', LastName='G2Ura Principal', Email='fixture@example.invalid',
  EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US', LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',
  Username='g2ura.'+DateTime.now().getTime()+'.'+Crypto.getRandomInteger()+'@example.invalid',
  ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id);
subject.IsActive=false; insert subject;
System.runAs(new User(Id=UserInfo.getUserId())) {
    Case data=new Case(Subject='G2Ura Principal Case',Status='New',Origin='Phone'); insert data;
    Id recordId=data.Id;
List<String> entries=new List<String>();
for(Id actor: new List<Id>{subject.Id,UserInfo.getUserId()}) {
    List<UserRecordAccess> found=[SELECT RecordId,HasReadAccess,HasEditAccess,HasTransferAccess FROM UserRecordAccess
       WHERE RecordId=:recordId AND UserId=:actor];
    String value=String.valueOf(found.size());
    for(UserRecordAccess item:found) value+='/'+item.HasReadAccess+'/'+item.HasEditAccess+'/'+item.HasTransferAccess;
    entries.add(value);
}
System.assert(false,'G2URA '+String.join(entries,',')); }
}
}
