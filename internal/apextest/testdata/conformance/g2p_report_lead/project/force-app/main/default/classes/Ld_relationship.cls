@IsTest
private class Ld_relationship {
    @IsTest static void obs() {
        List<CampaignMember> r = [SELECT Id, Lead.LastTransferDate FROM CampaignMember];
        System.assert(false, 'OBS|relationship=' + r.size());
    }
}
