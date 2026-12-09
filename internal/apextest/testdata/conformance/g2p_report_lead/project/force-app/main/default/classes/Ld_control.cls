@IsTest
private class Ld_control {
    @IsTest static void obs() {
        insert new Lead(LastName = 'g2p013', Company = 'g2p013');
        List<Lead> r = [SELECT Id, Company FROM Lead WHERE Company = 'g2p013' ORDER BY Company];
        System.assert(false, 'OBS|control=' + r.size());
    }
}
