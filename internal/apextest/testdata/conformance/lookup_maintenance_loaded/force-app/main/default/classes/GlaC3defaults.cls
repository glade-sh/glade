@IsTest private class GlaC3defaults {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void defaults() { observation(GlaCaptureObs.defaults('MaintenanceWorkRule', new List<String>{})); }
}
