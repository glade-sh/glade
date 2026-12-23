@IsTest
private class PtrMixedRowsLow {
    @IsTest static void probe() {
        System.assertEquals('ok;ok;ok/ok;ok', PtrBodies.mixedRows());
    }
}
