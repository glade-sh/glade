@IsTest
private class Ld_relPredicate {
    @IsTest static void obs() {
        List<CampaignMember> r = [SELECT Id FROM CampaignMember WHERE Lead.LastTransferDate = null];
        System.assert(false, 'OBS|relPredicate=' + r.size());
    }
}
