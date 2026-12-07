@IsTest
private class Juniper15AddAtSizeTest {
    @IsTest static void observe() {
        List<String> outcome = new List<String>();
        try {
            List<String> rows = new List<String>{'juniper'}; rows.add(1, 'alder'); outcome.add('size=' + rows.size());
        } catch (Exception fault) {
            outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
        }
        System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
    }
}
