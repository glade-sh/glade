@IsTest
private class ReflectionTest {
    @IsTest static void observe() {
        String element;
        try {
            Account ignored = (Account)(Object)new List<Object>{1};
        } catch (TypeException e) {
            element = e.getMessage().substringBetween('List<', '>');
        }
        List<String> result = new List<String>();
        for (String name : new List<String>{'ANY', element, 'Object', 'UnlistedProbeType'}) {
            Type resolved = Type.forName(name);
            result.add(name + '=' + (resolved == null ? 'null' : resolved.getName()));
        }
        System.assert(false, 'OBS|' + String.join(result, '|'));
    }
}
