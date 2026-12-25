@IsTest
private class CstPutIdRecordT {
    @IsTest static void run() { String came; try { came = CstPutIdRecord.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutIdRecord: ' + came); }
}
