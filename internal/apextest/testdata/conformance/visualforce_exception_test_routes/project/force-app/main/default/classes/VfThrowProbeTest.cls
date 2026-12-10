@IsTest
private class VfThrowProbeTest {
    @IsTest
    static void throwsVisualforce() {
        throw new VisualforceException('x');
    }
    @IsTest
    static void reportsVisualforce() {
        String r;
        try {
            if (r == null) {
        throw new VisualforceException('x');
    }
            r = 'no exception';
        } catch (Exception e) {
            r = 'type=' + e.getTypeName() + '|message=' + e.getMessage() + '|cause=' + (e.getCause() == null ? 'null' : e.getCause().getTypeName() + ':' + e.getCause().getMessage());
        }
        System.assert(false, 'P|vf|thrown|' + r);
    }
    @IsTest
    static void throwsWrapped() {
        try {
            throw new VisualforceException('x');
        } catch (Exception e) {
            throw new VfWrapException('wrapped', e);
        }
    }
    @IsTest
    static void throwsControl() {
        throw new VfFailException('control');
    }
}
