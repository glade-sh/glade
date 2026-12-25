@IsTest
private class CstPutObjectT {
    @IsTest static void run() { String came; try { came = CstPutObject.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutObject: ' + came); }
}
