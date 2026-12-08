@IsTest private class DateNullObserver {
    private static String observed(Boolean strictMode) {
        try {
            Object value = strictMode ? JSON.deserializeStrict('null', Date.class)
                                      : JSON.deserialize('null', Date.class);
            return 'value=' + String.valueOf(value);
        } catch (Exception e) {
            return e.getTypeName() + '|' + e.getMessage();
        }
    }
    @IsTest static void dateNull() { System.assert(false, 'OBS|' + observed(false)); }
    @IsTest static void dateNullStrict() { System.assert(false, 'OBS|' + observed(true)); }
}
