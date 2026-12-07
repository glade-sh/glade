@IsTest
private class DateSelectionTest {
    private static Object objectInput;

    private static Date selectDate(Boolean primaryType, Boolean secondaryType, Date primary, Date secondary) {
        Date selected = Date.valueOf(primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : null));
        return selected;
    }

    private static Date observeCase(String scenario) {
        Date first = Date.newInstance(2024, 2, 29);
        Date second = Date.newInstance(2025, 7, 19);
        if (scenario == 'primary-populated') {
            return selectDate(true, false, first, second);
        }
        if (scenario == 'secondary-populated') {
            return selectDate(false, true, first, second);
        }
        if (scenario == 'inline-null') {
            return selectDate(true, false, null, null);
        }
        Date primary = null;
        Date secondary = null;
        Boolean primaryType = true;
        Boolean secondaryType = false;
        if (scenario == 'date-cast-fallback') {
            return Date.valueOf(primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : (Date)null));
        }
        if (scenario == 'date-local') {
            Date selected = primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : null);
            return Date.valueOf(selected);
        }
        if (scenario == 'string-null') {
            String input = null;
            return Date.valueOf(input);
        }
        if (scenario == 'object-null') {
            Object input = null;
            return Date.valueOf(input);
        }
        if (scenario == 'static-object-from-string') {
            String input = null;
            objectInput = input;
            return Date.valueOf(objectInput);
        }
        System.assert(false, scenario);
        return null;
    }

    @IsTest
    static void observe() {
        Map<String, Object> observations = new Map<String, Object>();
        for (String scenario : new List<String>{'primary-populated', 'secondary-populated', 'inline-null', 'date-cast-fallback', 'date-local', 'string-null', 'object-null', 'static-object-from-string'}) {
            try {
                observations.put(scenario, observeCase(scenario));
            } catch (Exception e) {
                observations.put(scenario, e.getTypeName() + ': ' + e.getMessage());
            }
        }
        System.assert(false, 'OBS|' + JSON.serialize(observations));
    }
}
