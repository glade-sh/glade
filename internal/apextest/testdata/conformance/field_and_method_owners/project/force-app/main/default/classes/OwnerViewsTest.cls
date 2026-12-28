@IsTest
private class OwnerViewsTest {
    @IsTest static void throughParent() { System.assert(false, 'got ' + OwnerViews.changed()); }
    @IsTest static void bothPrivate() { System.assert(false, 'got ' + OwnerViews.privateWrites()); }
    @IsTest static void outside() { System.assert(false, 'got ' + OwnerViews.external()); }
    @IsTest static void callType() { System.assert(false, 'got ' + new OwnerViews.Caller().whichCall()); }
}
