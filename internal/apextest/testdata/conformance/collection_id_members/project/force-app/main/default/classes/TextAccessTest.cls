@IsTest
private class TextAccessTest {
    @IsTest static void copying() { System.assert(false, 'got ' + TextAccess.copying()); }
    @IsTest static void casting() { System.assert(false, 'got ' + TextAccess.casting()); }
}
