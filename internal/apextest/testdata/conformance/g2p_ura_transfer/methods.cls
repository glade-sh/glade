@IsTest private class G2UraTests50 {
@IsTest static void transfer() {
User subject=new User(Alias='g2ura', LastName='G2Ura Principal', Email='fixture@example.invalid',
  EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US', LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',
  Username='g2ura.'+DateTime.now().getTime()+'.'+Crypto.getRandomInteger()+'@example.invalid',
  ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id);
insert subject;
System.runAs(new User(Id=UserInfo.getUserId())) {
    Case data=new Case(Subject='G2Ura transfer case',Status='New',Origin='Phone'); insert data;
    Lead lead=new Lead(LastName='G2Ura transfer lead',Company='G2Ura'); insert lead;
    List<String> entries=new List<String>();
    for(Id recordId:new List<Id>{data.Id,lead.Id}) {
        for(Id actor:new List<Id>{subject.Id,UserInfo.getUserId()}) {
            List<UserRecordAccess> rows=[SELECT RecordId, HasReadAccess, HasEditAccess, HasTransferAccess, MaxAccessLevel
                FROM UserRecordAccess WHERE RecordId=:recordId AND UserId=:actor];
            String value=String.valueOf(rows.size());
            for(UserRecordAccess item:rows) value+='/'+item.HasReadAccess+'/'+item.HasEditAccess+'/'+item.HasTransferAccess+'/'+item.MaxAccessLevel;
            entries.add(value);
        }
    }
    System.assert(false,'G2URA '+String.join(entries,','));
}
}
@IsTest static void transferNarrow() {
User subject=new User(Alias='g2ura', LastName='G2Ura Principal', Email='fixture@example.invalid',
  EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US', LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',
  Username='g2ura.'+DateTime.now().getTime()+'.'+Crypto.getRandomInteger()+'@example.invalid',
  ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id);
insert subject;
System.runAs(new User(Id=UserInfo.getUserId())) {
    Case data=new Case(Subject='G2Ura transfer case',Status='New',Origin='Phone'); insert data;
    Lead lead=new Lead(LastName='G2Ura transfer lead',Company='G2Ura'); insert lead;
    List<String> entries=new List<String>();
    for(Id recordId:new List<Id>{data.Id,lead.Id}) {
        for(Id actor:new List<Id>{subject.Id,UserInfo.getUserId()}) {
            List<UserRecordAccess> rows=[SELECT RecordId, HasReadAccess, HasEditAccess, HasTransferAccess
                FROM UserRecordAccess WHERE RecordId=:recordId AND UserId=:actor];
            String value=String.valueOf(rows.size());
            for(UserRecordAccess item:rows) value+='/'+item.HasReadAccess+'/'+item.HasEditAccess+'/'+item.HasTransferAccess;
            entries.add(value);
        }
    }
    System.assert(false,'G2URA '+String.join(entries,','));
}
}

}
