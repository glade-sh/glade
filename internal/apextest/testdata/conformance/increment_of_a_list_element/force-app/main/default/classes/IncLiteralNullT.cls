@IsTest
private class IncLiteralNullT {
    @IsTest
    static void literalNull() {
        String r = 'done';
        try {
            Inc.plain[null]++;
        } catch (Exception e) {
            r = Inc.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + ' ' + Inc.plain);
    }
}
