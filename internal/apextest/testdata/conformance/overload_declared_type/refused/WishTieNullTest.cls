@IsTest
private class WishTieNullTest {
    @IsTest static void nullLiteral() {
        System.assert(false, 'got ' + WishTie.m(null));
    }
}
