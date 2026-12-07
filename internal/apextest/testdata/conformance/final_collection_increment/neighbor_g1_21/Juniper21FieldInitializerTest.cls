@IsTest
private class Juniper21FieldInitializerTest {
    @IsTest static void observe() {
        List<String> outcome = new List<String>();
        try {
            final Map<String,Juniper21FieldInitializerSupport> counters = new Map<String,Juniper21FieldInitializerSupport>{'alder' => new Juniper21FieldInitializerSupport()};
            Long snapshot = ++counters.get('alder').count;
            outcome.add('snapshot=' + snapshot);
        } catch (Exception fault) {
            outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
        }
        System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
    }
}
