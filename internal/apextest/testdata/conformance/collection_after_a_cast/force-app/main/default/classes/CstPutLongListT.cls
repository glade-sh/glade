@IsTest
private class CstPutLongListT {
    @IsTest static void run() { String came; try { came = CstPutLongList.run(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, 'ROWS\nCstPutLongList: ' + came); }
}
