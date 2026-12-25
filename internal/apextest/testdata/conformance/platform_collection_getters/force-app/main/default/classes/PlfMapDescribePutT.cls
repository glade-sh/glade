@IsTest
private class PlfMapDescribePutT {
    @IsTest static void run() { String came; try { came = PlfMapDescribePut.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nPlfMapDescribePut: ' + came); }
}
