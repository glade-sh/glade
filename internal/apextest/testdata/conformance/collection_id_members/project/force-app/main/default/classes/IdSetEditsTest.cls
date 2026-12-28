@IsTest
private class IdSetEditsTest {
    @IsTest static void direct() { System.assert(false, 'got ' + IdSetEdits.direct()); }
    @IsTest static void live() { System.assert(false, 'got ' + IdSetEdits.live()); }
}
