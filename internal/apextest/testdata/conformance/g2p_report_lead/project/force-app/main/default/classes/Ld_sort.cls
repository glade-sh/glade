@IsTest
private class Ld_sort {
    @IsTest static void obs() {
        insert new Lead(LastName = 'g2p013', Company = 'g2p013');
        List<Lead> r = [SELECT Id FROM Lead ORDER BY LastTransferDate];
        System.assert(false, 'OBS|sort=' + r.size());
    }
}
