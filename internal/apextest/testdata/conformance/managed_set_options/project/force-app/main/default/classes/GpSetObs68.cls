@IsTest
private class GpSetObs68 {
    // Saved-68 twin of the options probe (identical body).
    @IsTest
    static void collisionUnset() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe67.countCollisionUnset();
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs68|case=collisionUnset|' + observed);
    }

    @IsTest
    static void collisionExplicitTrue() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(true);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs68|case=collisionExplicitTrue|' + observed);
    }

    @IsTest
    static void collisionExplicitFalse() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(false);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs68|case=collisionExplicitFalse|' + observed);
    }

    @IsTest
    static void soloExplicitTrue() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countSoloExplicit(true);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs68|case=soloExplicitTrue|' + observed);
    }
}
