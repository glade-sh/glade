@IsTest
private class F2R06 {
    @IsTest static void probe() {
        CapNullOrder.CAPTURED.clear();
        try {
            CapNullOrder.probe('CalendarView', 'PublisherId');
        } catch (Exception e) {
            CapNullOrder.CAPTURED.add('UNCAUGHT|' + e.getTypeName() + ':' + e.getMessage());
        }
        System.assert(false, 'CAPTURE|' + String.join(CapNullOrder.CAPTURED, '\n'));
    }
}
