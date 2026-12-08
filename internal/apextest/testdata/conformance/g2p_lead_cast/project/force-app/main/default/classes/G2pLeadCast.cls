@IsTest
private class G2pLeadCast {
    @IsTest static void obs() {
        insert new Lead(Company = 'Synthetic', LastName = 'Clock');
        Lead row = [SELECT CreatedDate, LastTransferDate FROM Lead LIMIT 1];
        Date d = row.LastTransferDate;
        Object o = row.get('LastTransferDate');
        Datetime asDatetime = (Datetime)(Object)d;
        Datetime midnight = Date.today();
        System.assert(false, 'OBS|sameInput=' + (d == row.CreatedDate)
            + '|sameCast=' + (asDatetime == row.CreatedDate)
            + '|cast=' + JSON.serialize(asDatetime)
            + '|created=' + JSON.serialize(row.CreatedDate)
            + '|midnight=' + JSON.serialize(midnight)
            + '|zone=' + UserInfo.getTimeZone().getID()
            + '|midnightMatch=' + (d == midnight)
            + '|localMidnight=' + (d == Datetime.newInstance(d,Time.newInstance(0,0,0,0)))
            + '|gmtMidnight=' + (d == Datetime.newInstanceGMT(d,Time.newInstance(0,0,0,0)))
            + '|requery=' + (d == [SELECT LastTransferDate FROM Lead LIMIT 1].LastTransferDate)
            + '|jsonNormalized=' + (d == (Date)JSON.deserialize(JSON.serialize(d),Date.class)));
    }
}
