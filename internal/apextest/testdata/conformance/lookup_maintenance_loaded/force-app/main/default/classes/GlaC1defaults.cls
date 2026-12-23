@IsTest private class GlaC1defaults {
    private static void observation(String value) {
        System.assert(false, 'GLADE_CAPTURE ' + value);
    }
    @IsTest static void defaults() { observation(GlaCaptureObs.defaults('MaintenanceAsset', new List<String>{})); }
}
