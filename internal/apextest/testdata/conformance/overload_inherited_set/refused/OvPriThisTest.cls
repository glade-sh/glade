@IsTest
private class OvPriThisTest {
    private static String viaThisAnswer() {
        return new OvPriThis().viaThis();
    }
    @IsTest static void viaThis() {
        String got;
        try { got = viaThisAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
