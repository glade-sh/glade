@IsTest
private class Ld_select {
    @IsTest static void obs() {
        insert new Lead(LastName = 'g2p013', Company = 'g2p013');
        List<Lead> r = [SELECT LastTransferDate FROM Lead];
        System.assert(false, 'OBS|select=' + r.size());
    }
}
