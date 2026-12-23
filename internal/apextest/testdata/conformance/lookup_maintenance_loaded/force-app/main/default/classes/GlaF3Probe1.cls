@IsTest private class GlaF3Probe1 {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void plain() { observation(GlaCaptureObs.lookup('MaintenanceWorkRule', 'ParentMaintenancePlanId', false)); }
    @IsTest static void loaded() { observation(GlaCaptureObs.lookup('MaintenanceWorkRule', 'ParentMaintenancePlanId', true)); }
}
