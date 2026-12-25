@IsTest
private class WishCoalesce {
    private static String subBaseAnswer() {
        WishViewSub a = new WishViewSub(); WishViewBase b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void subBase() {
        String got;
        try { got = subBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subFaceAnswer() {
        WishViewSub a = new WishViewSub(); WishViewFace b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void subFace() {
        String got;
        try { got = subFaceAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subObjectAnswer() {
        WishViewSub a = new WishViewSub(); Object b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void subObject() {
        String got;
        try { got = subObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String integerLongAnswer() {
        Integer a = 1; Long b = 2;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void integerLong() {
        String got;
        try { got = integerLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String integerDecimalAnswer() {
        Integer a = 1; Decimal b = 2;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void integerDecimal() {
        String got;
        try { got = integerDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String integerDoubleAnswer() {
        Integer a = 1; Double b = 2;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void integerDouble() {
        String got;
        try { got = integerDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String longDecimalAnswer() {
        Long a = 1; Decimal b = 2;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void longDecimal() {
        String got;
        try { got = longDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String decimalDoubleAnswer() {
        Decimal a = 1; Double b = 2;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void decimalDouble() {
        String got;
        try { got = decimalDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String integerObjectAnswer() {
        Integer a = 1; Object b = 1;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void integerObject() {
        String got;
        try { got = integerObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String idTextAnswer() {
        Id a = '001000000000001AAA'; String b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void idText() {
        String got;
        try { got = idTextAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String accountRecordAnswer() {
        Account a = new Account(); SObject b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void accountRecord() {
        String got;
        try { got = accountRecordAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String accountsRecordsAnswer() {
        List<Account> a = new List<Account>(); List<SObject> b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void accountsRecords() {
        String got;
        try { got = accountsRecordsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classListsAnswer() {
        List<WishViewSub> a = new List<WishViewSub>(); List<WishViewBase> b = a;
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void classLists() {
        String got;
        try { got = classListsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String dateDatetimeAnswer() {
        Date a = Date.newInstance(2020, 1, 1); Datetime b = Datetime.newInstance(2020, 1, 1);
        return 'first=' + WishView.chosen(a ?? b) + ';exchanged=' + WishView.chosen(b ?? a);
    }
    @IsTest static void dateDatetime() {
        String got;
        try { got = dateDatetimeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String nullLiteralAnswer() {
        WishViewSub a = new WishViewSub();
        return WishView.chosen(a ?? null);
    }
    @IsTest static void nullLiteral() {
        String got;
        try { got = nullLiteralAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String assignedLongAnswer() {
        Integer a = 1; Long b = 2; Object o = a ?? b;
        return 'integer=' + (o instanceof Integer) + ';long=' + (o instanceof Long);
    }
    @IsTest static void assignedLong() {
        String got;
        try { got = assignedLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
