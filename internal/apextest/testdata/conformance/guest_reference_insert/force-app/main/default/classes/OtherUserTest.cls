@IsTest private class OtherUserTest {
    static void observe() {
        User other = [SELECT Id FROM User WHERE Id != :UserInfo.getUserId() LIMIT 1];
        System.assert(false, 'OTHER|' + [SELECT UserType FROM User WHERE Id = :other.Id].UserType);
    }
    @IsTest static void run1() { observe(); }
    @IsTest static void run2() { observe(); }
    @IsTest static void run3() { observe(); }
    @IsTest static void run4() { observe(); }
    @IsTest static void run5() { observe(); }
}
