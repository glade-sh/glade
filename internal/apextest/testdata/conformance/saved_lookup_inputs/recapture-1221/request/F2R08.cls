@IsTest
private class F2R08 {
    @IsTest static void probe() {
        CapNullOrder.CAPTURED.clear();
        try {
            CapNullOrder.probe('FeedComment', 'LastEditById');
        } catch (Exception e) {
            CapNullOrder.CAPTURED.add('UNCAUGHT|' + e.getTypeName() + ':' + e.getMessage());
        }
        System.assert(false, 'CAPTURE|' + String.join(CapNullOrder.CAPTURED, '\n'));
    }
}
