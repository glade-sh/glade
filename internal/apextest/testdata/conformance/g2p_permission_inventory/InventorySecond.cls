@IsTest
private class InventorySecond {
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
    @IsTest static void observe() {
        User actor = new User(ProfileId=UserInfo.getProfileId(),
            LastName='Probe', Alias='gpactor', Email='actor@example.invalid',
            Username='probe.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles');
        insert actor;
        System.runAs(actor) {
            System.assert(false, 'OBS|' + inventory());
        }
    }
}
