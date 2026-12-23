@IsTest private class GlaF2Probe1 {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void plain() { observation(GlaCaptureObs.lookup('MaintenancePlan', 'AccountId', false)); }
    @IsTest static void loaded() { observation(GlaCaptureObs.lookup('MaintenancePlan', 'AccountId', true)); }
}
