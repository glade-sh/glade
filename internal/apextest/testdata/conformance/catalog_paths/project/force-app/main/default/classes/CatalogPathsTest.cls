@IsTest private class CatalogPathsTest {
    @IsTest static void history() {
        System.assert(false, 'OBS|' + HistoryDetail.read());
    }
    @IsTest static void handles() {
        System.assert(false, 'OBS|' + HandleColumns.read());
    }
}
