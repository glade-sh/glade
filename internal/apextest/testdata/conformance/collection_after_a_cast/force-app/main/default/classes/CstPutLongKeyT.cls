@IsTest
private class CstPutLongKeyT {
    @IsTest static void run() { String came; try { came = CstPutLongKey.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutLongKey: ' + came); }
}
