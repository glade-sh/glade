@IsTest
private class UserRolePortalFieldTest {
    @IsTest static void istest_dynamic_role() {
        String s;
        try { List<SObject> rows = Database.query('SELECT Id, PortalRole FROM UserRole LIMIT 1'); s = 'rows=' + rows.size(); }
        catch (Exception e) { s = 'EXC|' + e.getTypeName() + '|' + e.getMessage(); }
        System.assert(false, 'UR|istest_dynamic_role|' + s);
    }
    @IsTest static void istest_static_type() {
        List<UserRole> rows = [SELECT Id, PortalType FROM UserRole LIMIT 1];
        Boolean hasRole = Schema.SObjectType.UserRole.fields.getMap().containsKey('PortalRole');
        Boolean hasType = Schema.SObjectType.UserRole.fields.getMap().containsKey('PortalType');
        System.assert(false, 'UR|istest_static_type|hasRole=' + hasRole + '|hasType=' + hasType);
    }
}
