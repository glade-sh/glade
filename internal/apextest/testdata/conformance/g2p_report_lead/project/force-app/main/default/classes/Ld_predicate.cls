@IsTest
private class Ld_predicate {
    @IsTest static void obs() {
        insert new Lead(LastName = 'g2p013', Company = 'g2p013');
        List<Lead> r = [SELECT Id FROM Lead WHERE LastTransferDate = null];
        System.assert(false, 'OBS|predicate=' + r.size());
    }
}
