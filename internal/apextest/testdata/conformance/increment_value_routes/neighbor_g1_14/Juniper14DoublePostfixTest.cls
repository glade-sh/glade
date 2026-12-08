@IsTest
private class Juniper14DoublePostfixTest {
    @IsTest static void observe() {
        List<String> outcome = new List<String>();
        try {
            List<Double> rows = new List<Double>{1.5}; rows[-1]++; outcome.add('returned');
        } catch (Exception fault) {
            outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
        }
        System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
    }
}
