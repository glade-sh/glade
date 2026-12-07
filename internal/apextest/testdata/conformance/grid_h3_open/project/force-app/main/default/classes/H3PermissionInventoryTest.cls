@IsTest
private class H3PermissionInventoryTest {
    @IsTest
    static void probe() {
        capture();
    }

    @IsTest
    static void standardUser() {
        Profile standard = [
            SELECT Id FROM Profile WHERE Name = 'Standard User' AND UserLicense.Name = 'Salesforce'
            LIMIT 1
        ];
        User principal = new User(
            ProfileId = standard.Id,
            LastName = 'H3 Principal',
            Alias = 'h3probe',
            Email = 'h3-probe@example.invalid',
            Username = 'h3-' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
            EmailEncodingKey = 'UTF-8',
            LanguageLocaleKey = 'en_US',
            LocaleSidKey = 'en_US',
            TimeZoneSidKey = 'America/Los_Angeles'
        );
        insert principal;
        System.runAs(principal) {
            capture();
        }
    }

    private static void capture() {
        List<String> profileFields = new List<String>();
        Map<String, Schema.SObjectField> profileDescribe = Schema.SObjectType.Profile.fields.getMap();
        for (String key : profileDescribe.keySet()) {
            if (key.toLowerCase().startsWith('permissions')) {
                profileFields.add(profileDescribe.get(key).getDescribe().getName());
            }
        }
        profileFields.sort();

        Id profileId = [SELECT ProfileId FROM User WHERE Id = :UserInfo.getUserId()].ProfileId;
        Profile profileRow = Database.query(
            'SELECT Name, ' + String.join(profileFields, ',') + ' FROM Profile WHERE Id = :profileId'
        );
        System.debug(LoggingLevel.ERROR, 'INT6|permission|Profile|header|' +
            JSON.serialize(new List<Object>{profileRow.Name, profileFields.size()}));
        for (String field : profileFields) {
            System.debug(LoggingLevel.ERROR, 'INT6|permission|Profile|field|' +
                JSON.serialize(new List<Object>{field, (Boolean)profileRow.get(field)}));
        }

        List<String> permissionSetFields = new List<String>();
        Map<String, Schema.SObjectField> permissionSetDescribe = Schema.SObjectType.PermissionSet.fields.getMap();
        for (String key : permissionSetDescribe.keySet()) {
            if (key.toLowerCase().startsWith('permissions')) {
                permissionSetFields.add(permissionSetDescribe.get(key).getDescribe().getName());
            }
        }
        permissionSetFields.sort();

        PermissionSet owned = Database.query(
            'SELECT Name, IsOwnedByProfile, ' + String.join(permissionSetFields, ',') +
            ' FROM PermissionSet WHERE ProfileId = :profileId LIMIT 1'
        );
        System.debug(LoggingLevel.ERROR, 'INT6|permission|PermissionSet|header|' +
            JSON.serialize(new List<Object>{owned.IsOwnedByProfile, permissionSetFields.size()}));
        for (String field : permissionSetFields) {
            System.debug(LoggingLevel.ERROR, 'INT6|permission|PermissionSet|field|' +
                JSON.serialize(new List<Object>{field, (Boolean)owned.get(field)}));
        }
        System.debug(LoggingLevel.ERROR, 'INT6|permission|end|true');
    }
}
