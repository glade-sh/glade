@IsTest
private class L2ChTest {
    @IsTest static void Account_201_same() { L2Ch.go('Account', 201, 'same'); }
    @IsTest static void L2ChAll_201_same() { L2Ch.go('L2ChAll__c', 201, 'same'); }
    @IsTest static void L2ChAll_201_untyped() { L2Ch.go('L2ChAll__c', 201, 'untyped'); }
    @IsTest static void L2ChAll_401_untyped() { L2Ch.go('L2ChAll__c', 401, 'untyped'); }
    @IsTest static void Account_201_untyped() { L2Ch.go('Account', 201, 'untyped'); }
}
