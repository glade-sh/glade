@IsTest
private class GpSetObs67 {
    // Saved-67 options probe: subscriber code only calls package methods.
    // Each case is its own test method with its own try/catch so one
    // exception cannot stop the others.
    @IsTest
    static void collisionUnset() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe67.countCollisionUnset();
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs67|case=collisionUnset|' + observed);
    }

    @IsTest
    static void collisionExplicitTrue() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(true);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs67|case=collisionExplicitTrue|' + observed);
    }

    @IsTest
    static void collisionExplicitFalse() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(false);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs67|case=collisionExplicitFalse|' + observed);
    }

    @IsTest
    static void soloExplicitTrue() {
        String observed;
        try {
            observed = 'ROWS=' + gladens004.QueryProbe68.countSoloExplicit(true);
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetObs67|case=soloExplicitTrue|' + observed);
    }
}
