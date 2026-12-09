@IsTest
private class G2pLeadDefault {
    @IsTest static void obs() {
        insert new Lead(Company = 'Synthetic', LastName = 'TransferDate');
        Lead row = [SELECT CreatedDate, LastTransferDate FROM Lead LIMIT 1];
        List<Lead> missing = [SELECT Id FROM Lead WHERE LastTransferDate = null];
        List<Lead> present = [SELECT Id FROM Lead WHERE LastTransferDate != null];
        System.assert(false, 'OBS|transfer=' + String.valueOf(row.LastTransferDate)
            + '|local=' + (row.LastTransferDate == row.CreatedDate.date())
            + '|gmt=' + (row.LastTransferDate == row.CreatedDate.dateGmt())
            + '|null=' + missing.size() + '|nonNull=' + present.size());
    }
}
