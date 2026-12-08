@IsTest private class AutoUserMode {
    @IsTest static void probe() {
        User u = [SELECT Id FROM User WHERE UserType = 'AutomatedProcess' LIMIT 1];
        System.runAs(u) {
            List<Account> rows = [SELECT Id FROM Account WITH USER_MODE];
            System.assertEquals(0, rows.size());
        }
    }
}
