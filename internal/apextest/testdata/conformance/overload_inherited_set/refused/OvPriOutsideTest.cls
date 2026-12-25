@IsTest
private class OvPriOutsideTest {
    private static String outsideAnswer() {
        return new OvPriSub().told('x');
    }
    @IsTest static void outside() {
        String got;
        try { got = outsideAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
