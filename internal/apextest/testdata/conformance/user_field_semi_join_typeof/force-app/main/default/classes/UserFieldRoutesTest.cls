@IsTest
private class UserFieldRoutesTest {
    @IsTest static void run() {
        List<String> out = new List<String>();
        String f = 'UserPermissionsJigsawProspectingUser';
        Map<String, String> queries = new Map<String, String>{
            'semi' => 'SELECT Id FROM Account WHERE OwnerId IN (SELECT Id FROM User WHERE ' + f + ' = false)',
            'anti' => 'SELECT Id FROM Account WHERE OwnerId NOT IN (SELECT Id FROM User WHERE ' + f + ' = false)',
            'semiAnd' => 'SELECT Id FROM Contact WHERE LastName != null AND OwnerId IN (SELECT Id FROM User WHERE JigsawImportLimitOverride = null)',
            'semiAbsent' => 'SELECT Id FROM Account WHERE OwnerId IN (SELECT Id FROM User WHERE NoSuchThing = false)',
            'semiOuter' => 'SELECT Id, ' + f + ' FROM Account WHERE OwnerId IN (SELECT Id FROM User)',
            'typeof' => 'SELECT Id, TYPEOF Owner WHEN User THEN ' + f + ' END FROM Case',
            'typeofElse' => 'SELECT Id, TYPEOF Owner WHEN Group THEN Name WHEN User THEN Id, ' + f + ' ELSE Id END FROM Case',
            'typeofGroup' => 'SELECT Id, TYPEOF Owner WHEN Group THEN ' + f + ' END FROM Case',
            'typeofAbsent' => 'SELECT Id, TYPEOF Owner WHEN User THEN NoSuchThing END FROM Case'
        };
        List<String> names = new List<String>(queries.keySet());
        names.sort();
        for (String name : names) {
            try { Database.query(queries.get(name)); out.add(name + '=ok'); }
            catch (Exception e) {
                String m = e.getMessage();
                Integer at = m.indexOf('No such column');
                out.add(name + '=' + (at < 0 ? m.replace('\n', '/').left(80) : m.substring(at).left(80)));
            }
        }
        throw new IllegalArgumentException('OBS|' + String.join(out, '|'));
    }
}
