@IsTest
private class OwnT {
    @IsTest
    static void insertLaterInBefore() {
        Own.run('1 before last', 'insert');
    }
    @IsTest
    static void insertOwnInBefore() {
        Own.run('1 before first', 'insert');
    }
    @IsTest
    static void insertLaterInAfter() {
        Own.run('2 after last', 'insert');
    }
    @IsTest
    static void insertOwnInAfter() {
        Own.run('2 after first', 'insert');
    }
    @IsTest
    static void insertSavedInBefore() {
        Own.run('3 before first', 'insert');
    }
    @IsTest
    static void insertSavedInAfter() {
        Own.run('4 after first', 'insert');
    }
    @IsTest
    static void insertOwnTriggerNew() {
        Own.run('trigger', 'insert');
    }
    @IsTest
    static void insertNothing() {
        Own.run('none', 'insert');
    }
    @IsTest
    static void insertPartialLaterInBefore() {
        Own.run('1 before last', 'insertPartial');
    }
    @IsTest
    static void insertPartialOwnInBefore() {
        Own.run('1 before first', 'insertPartial');
    }
    @IsTest
    static void insertPartialLaterInAfter() {
        Own.run('2 after last', 'insertPartial');
    }
    @IsTest
    static void insertPartialOwnInAfter() {
        Own.run('2 after first', 'insertPartial');
    }
    @IsTest
    static void insertPartialSavedInBefore() {
        Own.run('3 before first', 'insertPartial');
    }
    @IsTest
    static void insertPartialSavedInAfter() {
        Own.run('4 after first', 'insertPartial');
    }
    @IsTest
    static void insertPartialOwnTriggerNew() {
        Own.run('trigger', 'insertPartial');
    }
    @IsTest
    static void insertPartialNothing() {
        Own.run('none', 'insertPartial');
    }
    @IsTest
    static void updateLaterInBefore() {
        Own.run('1 before last', 'update');
    }
    @IsTest
    static void updateOwnInBefore() {
        Own.run('1 before first', 'update');
    }
    @IsTest
    static void updateLaterInAfter() {
        Own.run('2 after last', 'update');
    }
    @IsTest
    static void updateOwnInAfter() {
        Own.run('2 after first', 'update');
    }
    @IsTest
    static void updateSavedInBefore() {
        Own.run('3 before first', 'update');
    }
    @IsTest
    static void updateSavedInAfter() {
        Own.run('4 after first', 'update');
    }
    @IsTest
    static void updateOwnTriggerNew() {
        Own.run('trigger', 'update');
    }
    @IsTest
    static void updateNothing() {
        Own.run('none', 'update');
    }
    @IsTest
    static void updatePartialLaterInBefore() {
        Own.run('1 before last', 'updatePartial');
    }
    @IsTest
    static void updatePartialOwnInBefore() {
        Own.run('1 before first', 'updatePartial');
    }
    @IsTest
    static void updatePartialLaterInAfter() {
        Own.run('2 after last', 'updatePartial');
    }
    @IsTest
    static void updatePartialOwnInAfter() {
        Own.run('2 after first', 'updatePartial');
    }
    @IsTest
    static void updatePartialSavedInBefore() {
        Own.run('3 before first', 'updatePartial');
    }
    @IsTest
    static void updatePartialSavedInAfter() {
        Own.run('4 after first', 'updatePartial');
    }
    @IsTest
    static void updatePartialOwnTriggerNew() {
        Own.run('trigger', 'updatePartial');
    }
    @IsTest
    static void updatePartialNothing() {
        Own.run('none', 'updatePartial');
    }
}
