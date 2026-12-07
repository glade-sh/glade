@IsTest
private class SetRemovalProbeTest {
    @IsTest static void fieldDuring() {
        System.assert(false, 'remaining=' + SetRemovalProbe.fieldDuring());
    }

    @IsTest static void fieldAfter() {
        System.assert(false, 'remaining=' + SetRemovalProbe.fieldAfter());
    }

    @IsTest static void stringDuring() {
        System.assert(false, 'remaining=' + SetRemovalProbe.stringDuring());
    }

    @IsTest static void stringAfter() {
        System.assert(false, 'remaining=' + SetRemovalProbe.stringAfter());
    }
}
