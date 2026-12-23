@IsTest private class N1StagedTyped {
    @IsTest static void observe() {
        Account a = new Account(Name = 'N1 staged typed'); insert a;
        ExtlRecShrStagedRecord r = new ExtlRecShrStagedRecord(ParentRecordId = a.Id, Payload = 'typed', SourceName = 'src');
        r.Payload = r.Payload + '!';
        insert r;
        ExtlRecShrStagedRecord q = [SELECT Payload, SourceName, ParentRecordId, AccountId FROM ExtlRecShrStagedRecord WHERE Id = :r.Id];
        Schema.DescribeFieldResult d = ExtlRecShrStagedRecord.Payload.getDescribe();
        System.assert(false, 'OBS|' + JSON.serialize(new List<Object>{q.Payload, q.SourceName, q.ParentRecordId == a.Id, q.AccountId == null, d.getLength(), String.valueOf(d.getType())}));
    }
}
