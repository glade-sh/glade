@IsTest
private class RfT {
    @IsTest
    static void assignSeen() {
        RfMore.changed('assign', true);
    }
    @IsTest
    static void assignNotSeen() {
        RfMore.changed('assign', false);
    }
    @IsTest
    static void unassignSeen() {
        RfMore.changed('unassign', true);
    }
    @IsTest
    static void unassignNotSeen() {
        RfMore.changed('unassign', false);
    }
    @IsTest
    static void promoteSeen() {
        RfMore.changed('promote', true);
    }
    @IsTest
    static void promoteNotSeen() {
        RfMore.changed('promote', false);
    }
    @IsTest
    static void laterObject() {
        RfMore.later('object', false);
    }
    @IsTest
    static void laterOtherField() {
        RfMore.later('otherField', false);
    }
    @IsTest
    static void laterObjectGrant() {
        RfMore.later('objectGrant', false);
    }
    @IsTest
    static void laterNone() {
        RfMore.later('none', false);
    }
    @IsTest
    static void laterFields() {
        RfMore.later('fields', false);
    }
    @IsTest
    static void laterFieldMap() {
        RfMore.later('fieldMap', false);
    }
    @IsTest
    static void goneObject() {
        RfMore.later('object', true);
    }
    @IsTest
    static void goneOtherField() {
        RfMore.later('otherField', true);
    }
    @IsTest
    static void goneNone() {
        RfMore.later('none', true);
    }
    @IsTest
    static void goneFields() {
        RfMore.later('fields', true);
    }
}
