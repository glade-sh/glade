@IsTest public class CLASS {
    @IsTest static void runProbe() {
        User subject = new User(Alias='fir23', Email='probe@example.invalid', LastName='Fir Transfer',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles', ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            Username='fir-transfer.'+DateTime.now().getTime()+'@example.invalid');
        insert subject;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            Lead sample = new Lead(LastName='Fir transfer', Company='Fir oracle works');
            insert sample;
            List<UserRecordAccess> rows = [SELECT RecordId,HasReadAccess,HasEditAccess,HasTransferAccess
                FROM UserRecordAccess WHERE UserId=:subject.Id AND RecordId=:sample.Id];
            List<String> values = new List<String>();
            for (UserRecordAccess row : rows) values.add(row.HasReadAccess+'/'+row.HasEditAccess+'/'+row.HasTransferAccess);
            System.assert(false, 'ORACLE rows='+rows.size()+' '+String.join(values,','));
        }
    }
}
