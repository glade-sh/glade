@IsTest private class PswLoadedInsertTest {
    static Map<String, String> expected = new Map<String, String>{'loadedOutsideRunAs' => 'ok', 'loadedRows' => 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status:Operation failed due to fields being ina;CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status:Operation failed due to fields being ina|ok;CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status:Operation failed due to fields being ina', 'loadedRunAs' => 'ok|1:INVALID_CROSS_REFERENCE_KEY:', 'loadedSharing' => '1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status|1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status|1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status', 'loadedTouched' => '1:INVALID_FIELD_FOR_INSERT_UPDATE:Status|ok|1:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status'};
    static void check(String k, String got) { System.debug('OBS|' + k + '|' + got); System.assertEquals(expected.get(k), got, k); }
    private with sharing class WithS { String go() { return PswUtil.thrown(new List<SObject>{PswUtil.loadedGroup('W')}); } }
    private without sharing class WithoutS { String go() { return PswUtil.thrown(new List<SObject>{PswUtil.loadedGroup('WO')}); } }
    private inherited sharing class InheritedS { String go() { return PswUtil.thrown(new List<SObject>{PswUtil.loadedGroup('IN')}); } }
    @IsTest static void loadedSharing() {
        check('loadedSharing', new WithS().go() + '|' + new WithoutS().go() + '|' + new InheritedS().go());
    }
    @IsTest static void loadedTouched() {
        SObject same = PswUtil.loadedGroup('T1'); same.put('Status', 'Updated');
        SObject nulled = PswUtil.loadedGroup('T2'); nulled.put('Status', null);
        SObject lang = PswUtil.loadedGroup('T3'); lang.put('Language', 'en_US');
        check('loadedTouched', PswUtil.thrown(new List<SObject>{same}) + '|' + PswUtil.thrown(new List<SObject>{nulled}) + '|' + PswUtil.thrown(new List<SObject>{lang}));
    }
    @IsTest static void loadedRows() {
        List<SObject> two = new List<SObject>{PswUtil.loadedGroup('R1'), PswUtil.loadedGroup('R2')};
        List<SObject> mixed = new List<SObject>{new PermissionSetGroup(DeveloperName = 'PswGroupR3', MasterLabel = 'PswGroupR3'), PswUtil.loadedGroup('R4')};
        check('loadedRows', PswUtil.rows(Database.insert(two, false)) + '|' + PswUtil.rows(Database.insert(mixed, false)));
    }
    @IsTest static void loadedRunAs() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            SObject a = PermissionSetAssignment.SObjectType.newSObject(null, true);
            a.put('AssigneeId', UserInfo.getUserId());
            out = PswUtil.thrown(new List<SObject>{PswUtil.loadedGroup('RA')}) + '|' + PswUtil.thrown(new List<SObject>{a});
        }
        check('loadedRunAs', out);
    }
    @IsTest static void loadedOutsideRunAs() {
        SObject g = PswUtil.loadedGroup('OR');
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) { out = PswUtil.thrown(new List<SObject>{g}); }
        check('loadedOutsideRunAs', out);
    }
}
