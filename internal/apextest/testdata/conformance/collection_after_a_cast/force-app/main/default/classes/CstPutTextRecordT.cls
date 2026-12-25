@IsTest
private class CstPutTextRecordT {
    @IsTest static void run() { String came; try { came = CstPutTextRecord.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutTextRecord: ' + came); }
}
