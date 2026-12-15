@IsTest private class HeapSampleOperands {
    private static void measure(Integer arm) {
        if (arm == 0) {
            Integer reading = Limits.getHeapSize();
            System.assertEquals(-1, reading);
        }
        if (arm == 1) {
            System.assertEquals(-1, Limits.getHeapSize());
        }
        if (arm == 2) {
            System.assert(false, String.valueOf(Limits.getHeapSize()));
        }
        if (arm == 3) {
            System.assert(false, 'HEAP|' + Limits.getHeapSize());
        }
        Integer value = arm == 6 ? Math.abs(-1) : -1;
        if (arm == 5) {
            System.assertEquals(value, Limits.getHeapSize());
        }
        Integer reading = Limits.getHeapSize();
        System.assertEquals(-1, reading);
    }
    @IsTest static void assigned() { measure(0); }
    @IsTest static void literalArgument() { measure(1); }
    @IsTest static void booleanArgument() { measure(2); }
    @IsTest static void prefixOperand() { measure(3); }
    @IsTest static void localAssigned() { measure(4); }
    @IsTest static void localArgument() { measure(5); }
    @IsTest static void coldMath() { measure(6); }
}
