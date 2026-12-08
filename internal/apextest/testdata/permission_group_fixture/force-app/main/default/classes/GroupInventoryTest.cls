@IsTest
private class GroupInventoryTest {
    @TestSetup
    static void seed() {
        Map<String, PermissionSet> byName = new Map<String, PermissionSet>();
        for (PermissionSet row : [
            SELECT Name, PermissionSetGroupId
            FROM PermissionSet
            WHERE Name = 'SamplePresentGroup'
        ]) {
            byName.put(row.Name, row);
        }

        PermissionSet member = [SELECT Id FROM PermissionSet WHERE Name = 'SampleMember'];
        PermissionSetGroupComponent component = new PermissionSetGroupComponent(
            PermissionSetGroupId = byName.get('SamplePresentGroup').PermissionSetGroupId,
            PermissionSetId = member.Id
        );
        insert component;
        Test.calculatePermissionSetGroup(component.PermissionSetGroupId);

        String address = 'sample.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid';
        User assignee = new User(
            Alias = 'sample', LastName = 'Sample', Email = address, Username = address,
            ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US'
        );
        insert assignee;
        insert new PermissionSetAssignment(
            AssigneeId = assignee.Id,
            PermissionSetGroupId = component.PermissionSetGroupId
        );
    }

    @IsTest
    static void componentExposed() {
        PermissionSetGroup permissionGroup = [
            SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'SamplePresentGroup'
        ];
        PermissionSet member = [SELECT Id FROM PermissionSet WHERE Name = 'SampleMember'];
        System.assertEquals(1, [
            SELECT COUNT() FROM PermissionSetGroupComponent
            WHERE PermissionSetGroupId = :permissionGroup.Id AND PermissionSetId = :member.Id
        ]);
    }

    @IsTest
    static void inventory() {
        PermissionSetGroup permissionGroup = [
            SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'SamplePresentGroup'
        ];
        PermissionSetAssignment assignment = [
            SELECT AssigneeId, PermissionSetId FROM PermissionSetAssignment
            WHERE PermissionSetGroupId = :permissionGroup.Id
        ];
        User assignee = [SELECT Id FROM User WHERE Id = :assignment.AssigneeId];
        System.runAs(assignee) {
            System.assertEquals(assignee.Id, UserInfo.getUserId());
            PermissionSet backing = [
                SELECT Id, PermissionSetGroupId FROM PermissionSet WHERE Name = 'SamplePresentGroup'
            ];
            System.assertEquals(permissionGroup.Id, backing.PermissionSetGroupId);
            System.assertEquals(backing.Id, assignment.PermissionSetId);
            List<PermissionSetGroup> groups = [
                SELECT DeveloperName FROM PermissionSetGroup
                WHERE DeveloperName IN ('SamplePresentGroup', 'SampleAbsentGroup') WITH SYSTEM_MODE
            ];
            System.assertEquals(1, groups.size());
            System.assertEquals('SamplePresentGroup', groups[0].DeveloperName);
        }
    }
}
