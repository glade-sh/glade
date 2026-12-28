@IsTest private class KeyReadingsTest {
    @IsTest static void checkplain() { System.assert(false, KeyReadings.plainKeys()); }
    @IsTest static void checkcustom() { System.assert(false, KeyReadings.customKeys()); }
    @IsTest static void checkfresh() { System.assert(false, KeyReadings.freshKeys()); }
    @IsTest static void checksaved() { System.assert(false, KeyReadings.savedKeys()); }
    @IsTest static void checkqueried() { System.assert(false, KeyReadings.queriedKeys()); }
    @IsTest static void checkids() { System.assert(false, KeyReadings.idsKeys()); }
    @IsTest static void checkshades() { System.assert(false, KeyReadings.shadesKeys()); }
}
