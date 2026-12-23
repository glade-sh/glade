@IsTest
private class F2C09 {
    static void emit(Integer k) {
        CapNullOrder.CAPTURED.clear();
        try {
            CapNullOrder.probe('FeedComment', 'RelatedRecordId');
        } catch (Exception e) {
            CapNullOrder.CAPTURED.add('UNCAUGHT|' + e.getTypeName() + ':' + e.getMessage());
        }
        // the assert message is cut near 4000 chars: method k reports chunk k of the lines (<= 3600 chars each)
        List<String> chunk = new List<String>();
        Integer idx = 0, size = 0;
        for (String s : CapNullOrder.CAPTURED) {
            Integer add = s.length() + 1;
            if (size > 0 && size + add > 3600) { idx++; size = 0; }
            size += add;
            if (idx == k) chunk.add(s);
        }
        System.assert(false, 'CAPTURE' + k + '/' + (idx + 1) + '|' + String.join(chunk, '\n'));
    }
    @IsTest static void c00() { emit(0); }
    @IsTest static void c01() { emit(1); }
    @IsTest static void c02() { emit(2); }
    @IsTest static void c03() { emit(3); }
}
