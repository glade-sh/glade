@IsTest
private class InventoryDetails {
    private static void observe(SObjectType obj, Integer first) {
        String objectName = obj.getDescribe().getName();
        Map<String, SObjectField> fields = obj.getDescribe().fields.getMap();
        List<String> names = new List<String>();
        for (String key : fields.keySet()) {
            if (key.startsWith('permissions')) names.add(fields.get(key).getDescribe().getName());
        }
        names.sort();
        List<String> cols = new List<String>();
        for (Integer i = first; i < names.size() && i < first + 10; i++) cols.add(names[i]);
        Id pid = UserInfo.getProfileId();
        String condition = objectName == 'Profile' ? 'Id' : 'ProfileId';
        SObject row = Database.query('SELECT ' + String.join(cols, ',') + ' FROM ' + objectName +
            ' WHERE ' + condition + ' = :pid LIMIT 1');
        List<String> values = new List<String>();
        for (String col : cols) values.add(col + '=' + String.valueOf(row.get(col)));
        System.assert(false, 'DETAIL|' + String.join(values, '|'));
    }
    @IsTest static void profile0() { observe(Profile.SObjectType, 0); }
    @IsTest static void profile10() { observe(Profile.SObjectType, 10); }
    @IsTest static void profile20() { observe(Profile.SObjectType, 20); }
    @IsTest static void profile30() { observe(Profile.SObjectType, 30); }
    @IsTest static void profile40() { observe(Profile.SObjectType, 40); }
    @IsTest static void profile50() { observe(Profile.SObjectType, 50); }
    @IsTest static void profile60() { observe(Profile.SObjectType, 60); }
    @IsTest static void profile70() { observe(Profile.SObjectType, 70); }
    @IsTest static void profile80() { observe(Profile.SObjectType, 80); }
    @IsTest static void profile90() { observe(Profile.SObjectType, 90); }
    @IsTest static void profile100() { observe(Profile.SObjectType, 100); }
    @IsTest static void profile110() { observe(Profile.SObjectType, 110); }
    @IsTest static void profile120() { observe(Profile.SObjectType, 120); }
    @IsTest static void profile130() { observe(Profile.SObjectType, 130); }
    @IsTest static void profile140() { observe(Profile.SObjectType, 140); }
    @IsTest static void profile150() { observe(Profile.SObjectType, 150); }
    @IsTest static void profile160() { observe(Profile.SObjectType, 160); }
    @IsTest static void profile170() { observe(Profile.SObjectType, 170); }
    @IsTest static void profile180() { observe(Profile.SObjectType, 180); }
    @IsTest static void profile190() { observe(Profile.SObjectType, 190); }
    @IsTest static void profile200() { observe(Profile.SObjectType, 200); }
    @IsTest static void profile210() { observe(Profile.SObjectType, 210); }
    @IsTest static void profile220() { observe(Profile.SObjectType, 220); }
    @IsTest static void profile230() { observe(Profile.SObjectType, 230); }
    @IsTest static void profile240() { observe(Profile.SObjectType, 240); }
    @IsTest static void profile250() { observe(Profile.SObjectType, 250); }
    @IsTest static void profile260() { observe(Profile.SObjectType, 260); }
    @IsTest static void profile270() { observe(Profile.SObjectType, 270); }
    @IsTest static void profile280() { observe(Profile.SObjectType, 280); }
    @IsTest static void profile290() { observe(Profile.SObjectType, 290); }
    @IsTest static void profile300() { observe(Profile.SObjectType, 300); }
    @IsTest static void profile310() { observe(Profile.SObjectType, 310); }
    @IsTest static void profile320() { observe(Profile.SObjectType, 320); }
    @IsTest static void profile330() { observe(Profile.SObjectType, 330); }
    @IsTest static void profile340() { observe(Profile.SObjectType, 340); }
    @IsTest static void profile350() { observe(Profile.SObjectType, 350); }
    @IsTest static void profile360() { observe(Profile.SObjectType, 360); }
    @IsTest static void profile370() { observe(Profile.SObjectType, 370); }
    @IsTest static void profile380() { observe(Profile.SObjectType, 380); }
    @IsTest static void profile390() { observe(Profile.SObjectType, 390); }
    @IsTest static void profile400() { observe(Profile.SObjectType, 400); }
    @IsTest static void profile410() { observe(Profile.SObjectType, 410); }
    @IsTest static void profile420() { observe(Profile.SObjectType, 420); }
    @IsTest static void profile430() { observe(Profile.SObjectType, 430); }
    @IsTest static void permissionset0() { observe(PermissionSet.SObjectType, 0); }
    @IsTest static void permissionset10() { observe(PermissionSet.SObjectType, 10); }
    @IsTest static void permissionset20() { observe(PermissionSet.SObjectType, 20); }
    @IsTest static void permissionset30() { observe(PermissionSet.SObjectType, 30); }
    @IsTest static void permissionset40() { observe(PermissionSet.SObjectType, 40); }
    @IsTest static void permissionset50() { observe(PermissionSet.SObjectType, 50); }
    @IsTest static void permissionset60() { observe(PermissionSet.SObjectType, 60); }
    @IsTest static void permissionset70() { observe(PermissionSet.SObjectType, 70); }
    @IsTest static void permissionset80() { observe(PermissionSet.SObjectType, 80); }
    @IsTest static void permissionset90() { observe(PermissionSet.SObjectType, 90); }
    @IsTest static void permissionset100() { observe(PermissionSet.SObjectType, 100); }
    @IsTest static void permissionset110() { observe(PermissionSet.SObjectType, 110); }
    @IsTest static void permissionset120() { observe(PermissionSet.SObjectType, 120); }
    @IsTest static void permissionset130() { observe(PermissionSet.SObjectType, 130); }
    @IsTest static void permissionset140() { observe(PermissionSet.SObjectType, 140); }
    @IsTest static void permissionset150() { observe(PermissionSet.SObjectType, 150); }
    @IsTest static void permissionset160() { observe(PermissionSet.SObjectType, 160); }
    @IsTest static void permissionset170() { observe(PermissionSet.SObjectType, 170); }
    @IsTest static void permissionset180() { observe(PermissionSet.SObjectType, 180); }
    @IsTest static void permissionset190() { observe(PermissionSet.SObjectType, 190); }
    @IsTest static void permissionset200() { observe(PermissionSet.SObjectType, 200); }
    @IsTest static void permissionset210() { observe(PermissionSet.SObjectType, 210); }
    @IsTest static void permissionset220() { observe(PermissionSet.SObjectType, 220); }
    @IsTest static void permissionset230() { observe(PermissionSet.SObjectType, 230); }
    @IsTest static void permissionset240() { observe(PermissionSet.SObjectType, 240); }
    @IsTest static void permissionset250() { observe(PermissionSet.SObjectType, 250); }
    @IsTest static void permissionset260() { observe(PermissionSet.SObjectType, 260); }
    @IsTest static void permissionset270() { observe(PermissionSet.SObjectType, 270); }
    @IsTest static void permissionset280() { observe(PermissionSet.SObjectType, 280); }
    @IsTest static void permissionset290() { observe(PermissionSet.SObjectType, 290); }
    @IsTest static void permissionset300() { observe(PermissionSet.SObjectType, 300); }
    @IsTest static void permissionset310() { observe(PermissionSet.SObjectType, 310); }
    @IsTest static void permissionset320() { observe(PermissionSet.SObjectType, 320); }
    @IsTest static void permissionset330() { observe(PermissionSet.SObjectType, 330); }
    @IsTest static void permissionset340() { observe(PermissionSet.SObjectType, 340); }
    @IsTest static void permissionset350() { observe(PermissionSet.SObjectType, 350); }
    @IsTest static void permissionset360() { observe(PermissionSet.SObjectType, 360); }
    @IsTest static void permissionset370() { observe(PermissionSet.SObjectType, 370); }
    @IsTest static void permissionset380() { observe(PermissionSet.SObjectType, 380); }
    @IsTest static void permissionset390() { observe(PermissionSet.SObjectType, 390); }
    @IsTest static void permissionset400() { observe(PermissionSet.SObjectType, 400); }
    @IsTest static void permissionset410() { observe(PermissionSet.SObjectType, 410); }
    @IsTest static void permissionset420() { observe(PermissionSet.SObjectType, 420); }
    @IsTest static void permissionset430() { observe(PermissionSet.SObjectType, 430); }
}
