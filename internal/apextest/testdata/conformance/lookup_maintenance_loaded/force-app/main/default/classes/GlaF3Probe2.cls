@IsTest private class GlaF3Probe2 {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void plain() { observation(GlaCaptureObs.lookup('MaintenanceWorkRule', 'ParentMaintenanceRecordId', false)); }
    @IsTest static void loaded() { observation(GlaCaptureObs.lookup('MaintenanceWorkRule', 'ParentMaintenanceRecordId', true)); }
}
