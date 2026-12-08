@IsTest
private class G2pLeadGrant {
    @IsTest static void obs() {
        insert new Lead(LastName = 'ReadGrant', Company = 'Synthetic');
        List<String> observations = new List<String>();
        try {
            Lead row = [SELECT LastTransferDate FROM Lead LIMIT 1];
            observations.add('dateToday=' + (row.LastTransferDate == Date.today()));
        } catch (Exception e) {
            observations.add('dateToday=' + e.getTypeName() + ': ' + e.getMessage());
        }
        try {
            List<Lead> rows = [SELECT Id FROM Lead WHERE LastTransferDate = null];
            observations.add('predicate=' + rows.size());
        } catch (Exception e) {
            observations.add('predicate=' + e.getTypeName() + ': ' + e.getMessage());
        }
        try {
            List<Lead> rows = [SELECT Id FROM Lead ORDER BY LastTransferDate];
            observations.add('sort=' + rows.size());
        } catch (Exception e) {
            observations.add('sort=' + e.getTypeName() + ': ' + e.getMessage());
        }
        try {
            List<CampaignMember> rows = [SELECT Id, Lead.LastTransferDate FROM CampaignMember];
            observations.add('relationship=' + rows.size());
        } catch (Exception e) {
            observations.add('relationship=' + e.getTypeName() + ': ' + e.getMessage());
        }
        try {
            Database.query('SELECT G2pMissingField__c FROM Lead');
            observations.add('missing=accepted');
        } catch (Exception e) {
            observations.add('missing=' + e.getTypeName() + ': ' + e.getMessage());
        }
        System.assert(false, 'OBS|' + String.join(observations, '|'));
    }
}
