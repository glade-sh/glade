@IsTest
private class G2pLeadClock {
    @IsTest static void obs() {
        insert new Lead(Company = 'Synthetic', LastName = 'Clock');
        Lead row = [SELECT CreatedDate, LastTransferDate FROM Lead LIMIT 1];
        Date d = row.LastTransferDate;
        Object o = row.get('LastTransferDate');
        System.assert(false, 'OBS|transfer=' + String.valueOf(d)
            + '|today=' + String.valueOf(Date.today())
            + '|created=' + String.valueOf(row.CreatedDate)
            + '|gmt=' + String.valueOf(row.CreatedDate.dateGmt())
            + '|local=' + String.valueOf(row.CreatedDate.date())
            + '|json=' + JSON.serialize(o)
            + '|jsonD=' + JSON.serialize(Date.today())
            + '|jsonDT=' + JSON.serialize(row.CreatedDate)
            + '|describe=' + Lead.LastTransferDate.getDescribe().getType()
            + '|typeD=' + (o instanceof Date)
            + '|typeDT=' + (o instanceof Datetime)
            + '|days=' + Date.today().daysBetween(d)
            + '|eq=' + (d == Date.valueOf(String.valueOf(d)))
            + '|self=' + (d == row.LastTransferDate)
            + '|equalMethod=' + d.equals(Date.today()));
    }
}
