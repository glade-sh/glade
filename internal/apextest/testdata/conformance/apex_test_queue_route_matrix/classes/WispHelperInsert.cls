@IsTest
private without sharing class WispHelperInsert {
    @IsTest static void probe() {
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', WispEnqueuer.run());
    }
}
