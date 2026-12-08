@IsTest private class FlowNumberRuntimeTypeTest {
    @IsTest static void probe() {
        Flow.Interview zero = Flow.Interview.createInterview('CedarScalarZero', new Map<String, Object>());
        zero.start();
        Object boxedZero = zero.getVariableValue('Result');
        String intCast;
        try {
            intCast = String.valueOf((Integer)boxedZero);
        } catch (TypeException e) {
            intCast = e.getTypeName();
        }

        Flow.Interview withDefault = Flow.Interview.createInterview('CedarScalarDefault', new Map<String, Object>());
        withDefault.start();
        Object boxedDefault = withDefault.getVariableValue('Result');
        System.assert(false, 'FLOW_NUMBER|zero=' + JSON.serialize(boxedZero) + '|integerCast=' + intCast
            + '|default=' + JSON.serialize(boxedDefault) + '|scale=' + ((Decimal)boxedDefault).scale());
    }
}
