@IsTest
private class Ld_relSort {
    @IsTest static void obs() {
        List<CampaignMember> r = [SELECT Id FROM CampaignMember ORDER BY Lead.LastTransferDate];
        System.assert(false, 'OBS|relSort=' + r.size());
    }
}
