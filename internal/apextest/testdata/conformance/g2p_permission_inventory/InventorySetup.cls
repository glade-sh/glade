@IsTest
private class InventorySetup {
    private static String inventory() {
        List<String> summaries = new List<String>();
        Id profileId = UserInfo.getProfileId();
        for (SObjectType objectType : new List<SObjectType>{Profile.SObjectType, PermissionSet.SObjectType}) {
            String objectName = objectType.getDescribe().getName();
            Map<String, Schema.SObjectField> fields = objectType.getDescribe().fields.getMap();
            List<String> names = new List<String>();
            for (String key : fields.keySet()) {
                if (key.startsWith('permissions')) names.add(fields.get(key).getDescribe().getName());
            }
            names.sort();
            String condition = objectName == 'Profile' ? 'Id' : 'ProfileId';
            SObject row = Database.query('SELECT ' + String.join(names, ',') + ' FROM ' +
                objectName + ' WHERE ' + condition + ' = :profileId LIMIT 1');
            List<String> values = new List<String>();
            for (String name : names) values.add(name + '=' + String.valueOf(row.get(name)));
            summaries.add(objectName + '=' + names.size() + '/' +
                EncodingUtil.convertToHex(Crypto.generateDigest('SHA-256', Blob.valueOf(String.join(values, '|')))));
        }
        return String.join(summaries, ',');
    }
    @TestSetup static void seed() {
        insert new Account(Name=inventory());
    }
    @IsTest static void observe() {
        System.assert(false, 'OBS|' + [SELECT Name FROM Account LIMIT 1].Name);
    }
}
