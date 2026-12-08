Map<String, Object> observations = new Map<String, Object>();
for (String scenario : new List<String>{'primary-populated', 'secondary-populated', 'inline-null', 'date-cast-fallback', 'date-local', 'string-null', 'object-null', 'static-object-from-string'}) {
    Boolean primaryType = scenario != 'secondary-populated';
    Boolean secondaryType = scenario == 'secondary-populated';
    Boolean populated = scenario.endsWith('populated');
    Date primary = populated ? Date.newInstance(2024, 2, 29) : null;
    Date secondary = populated ? Date.newInstance(2025, 7, 19) : null;
    try {
        Date selected;
        if (scenario == 'date-cast-fallback') {
            selected = Date.valueOf(primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : (Date)null));
        } else if (scenario == 'date-local') {
            Date input = primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : null);
            selected = Date.valueOf(input);
        } else if (scenario == 'string-null') {
            String input = null;
            selected = Date.valueOf(input);
        } else if (scenario == 'object-null') {
            Object input = null;
            selected = Date.valueOf(input);
        } else if (scenario == 'static-object-from-string') {
            String input = null;
            DateSelectionProbe.objectInput = input;
            selected = Date.valueOf(DateSelectionProbe.objectInput);
        } else {
            selected = Date.valueOf(primaryType && primary != null ? primary : (secondaryType && secondary != null ? secondary : null));
        }
        observations.put(scenario, selected);
    } catch (Exception e) {
        observations.put(scenario, e.getTypeName() + ': ' + e.getMessage());
    }
}
System.debug('OBS|' + JSON.serialize(observations));
