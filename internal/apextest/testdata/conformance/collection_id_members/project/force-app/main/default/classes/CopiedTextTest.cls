@IsTest
private class CopiedTextTest {
    @IsTest static void byId() { System.assert(false, 'got ' + CopiedText.byId()); }
    @IsTest static void byText() { System.assert(false, 'got ' + CopiedText.byText()); }
}
