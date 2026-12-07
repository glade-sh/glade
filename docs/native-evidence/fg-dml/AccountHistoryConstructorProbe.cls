@IsTest private class AccountHistoryConstructorProbe {
    @IsTest static void probe() {
AccountHistory row = new AccountHistory(Field='Name');
System.debug('OBSERVED|accepted');

    }
}
