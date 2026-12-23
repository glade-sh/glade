@IsTest
private class F2R02 {
    @IsTest static void probe() {
        CapNullOrder.CAPTURED.clear();
        try {
            CapNullOrder.probe('ApptBundleAggrPolicy', 'FilterCriteriaId');
        } catch (Exception e) {
            CapNullOrder.CAPTURED.add('UNCAUGHT|' + e.getTypeName() + ':' + e.getMessage());
        }
        System.assert(false, 'CAPTURE|' + String.join(CapNullOrder.CAPTURED, '\n'));
    }
}
