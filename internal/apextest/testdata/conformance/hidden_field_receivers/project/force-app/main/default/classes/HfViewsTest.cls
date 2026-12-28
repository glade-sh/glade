@IsTest
private class HfViewsTest {
    @IsTest static void calls() { System.assert(false, 'got ' + HfViews.calls()); }
    @IsTest static void containers() { System.assert(false, 'got ' + HfViews.containers()); }
    @IsTest static void members() { System.assert(false, 'got ' + HfViews.members()); }
    @IsTest static void writes() { System.assert(false, 'got ' + HfViews.writes()); }
    @IsTest static void stored() { System.assert(false, 'got ' + HfViews.stored()); }
}
