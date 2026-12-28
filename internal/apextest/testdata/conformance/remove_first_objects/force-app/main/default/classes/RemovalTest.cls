@IsTest private class RemovalTest {
    @IsTest static void checkRemovePlainMark() { System.assert(false, RemovalChecks.checkPlainMark('RemovePlainMark')); }
    @IsTest static void checkRemovePlainMarkBox() { System.assert(false, RemovalChecks.checkPlainMark('RemovePlainMarkBox')); }
    @IsTest static void checkRemoveEqualMark() { System.assert(false, RemovalChecks.checkEqualMark('RemoveEqualMark')); }
    @IsTest static void checkRemoveEqualMarkBox() { System.assert(false, RemovalChecks.checkEqualMark('RemoveEqualMarkBox')); }
}
