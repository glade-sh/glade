@IsTest private class GlaF1Probe1 {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void plain() { observation(GlaCaptureObs.lookup('MaintenanceAsset', 'WorkTypeId', false)); }
    @IsTest static void loaded() { observation(GlaCaptureObs.lookup('MaintenanceAsset', 'WorkTypeId', true)); }
}
