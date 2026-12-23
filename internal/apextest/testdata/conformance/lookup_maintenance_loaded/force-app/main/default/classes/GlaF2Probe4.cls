@IsTest private class GlaF2Probe4 {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void plain() { observation(GlaCaptureObs.lookup('MaintenancePlan', 'WorkTypeId', false)); }
    @IsTest static void loaded() { observation(GlaCaptureObs.lookup('MaintenancePlan', 'WorkTypeId', true)); }
}
