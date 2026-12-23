@IsTest private class GlaC2defaults {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void defaults() { observation(GlaCaptureObs.defaults('MaintenancePlan', new List<String>{})); }
}
