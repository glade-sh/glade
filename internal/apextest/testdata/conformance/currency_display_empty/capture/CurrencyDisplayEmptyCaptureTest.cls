@IsTest
private class CurrencyDisplayEmptyCaptureTest {
    @IsTest static void captureRows() {
        System.assert(false, 'CURRENCY_EMPTY_TEST|' + JSON.serialize(CurrencyDisplayEmptyProbe.observe()));
    }
}
