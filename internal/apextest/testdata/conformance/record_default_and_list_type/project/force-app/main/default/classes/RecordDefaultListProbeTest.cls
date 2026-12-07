@IsTest private class RecordDefaultListProbeTest {
    @IsTest static void observe() {
        Map<String,Object> observation = RecordDefaultListProbe.observe();
        Map<String,Object> defaults = (Map<String,Object>)observation.get('defaultsTrue');
        System.assertEquals('0.00', JSON.serialize(defaults.get('sum')));
        System.assertEquals('0.00', JSON.serialize(defaults.get('filteredSum')));
        System.assert(false, 'OBSERVED|observe|' + JSON.serialize(observation));
    }
}
