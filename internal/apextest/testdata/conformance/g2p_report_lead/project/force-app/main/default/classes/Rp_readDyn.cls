@IsTest
private class Rp_readDyn {
    @IsTest static void obs() {
        insert new Account(Name = 'g2p013');
        SObject a = Database.query('SELECT Id FROM Account LIMIT 1')[0];
        Object n = a.get('Phone');
        System.assert(false, 'not reached ' + n);
    }
}
