@IsTest
private class OvtNumbersTest {
    private static String set01LongDecimalAnswer() {
        Integer i = 1;
        return OvtNumbers.longDecimal(i);
    }
    @IsTest static void set01LongDecimal() {
        String got;
        try { got = set01LongDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set02LongDecimalAnswer() {
        Object o = 1; Decimal d = 1;
        return OvtNumbers.longDecimal(d);
    }
    @IsTest static void set02LongDecimal() {
        String got;
        try { got = set02LongDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set03LongDoubleAnswer() {
        Integer i = 1;
        return OvtNumbers.longDouble(i);
    }
    @IsTest static void set03LongDouble() {
        String got;
        try { got = set03LongDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set05DecimalDoubleAnswer() {
        Integer i = 1;
        return OvtNumbers.decimalDouble(i);
    }
    @IsTest static void set05DecimalDouble() {
        String got;
        try { got = set05DecimalDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set06DecimalDoubleAnswer() {
        Long i = 1;
        return OvtNumbers.decimalDouble(i);
    }
    @IsTest static void set06DecimalDouble() {
        String got;
        try { got = set06DecimalDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set07DecimalDoubleAnswer() {
        return OvtNumbers.decimalDouble(1.5);
    }
    @IsTest static void set07DecimalDouble() {
        String got;
        try { got = set07DecimalDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set08DecimalDoubleAnswer() {
        Double x = 1;
        return OvtNumbers.decimalDouble(x);
    }
    @IsTest static void set08DecimalDouble() {
        String got;
        try { got = set08DecimalDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set09ObjectLongAnswer() {
        Integer i = 1;
        return OvtNumbers.objectLong(i);
    }
    @IsTest static void set09ObjectLong() {
        String got;
        try { got = set09ObjectLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set10ObjectLongAnswer() {
        Decimal d = 1;
        return OvtNumbers.objectLong(d);
    }
    @IsTest static void set10ObjectLong() {
        String got;
        try { got = set10ObjectLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set11ObjectLongAnswer() {
        Object o = 1;
        return OvtNumbers.objectLong(o);
    }
    @IsTest static void set11ObjectLong() {
        String got;
        try { got = set11ObjectLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set12ObjectLongAnswer() {
        Object o = 1L;
        return OvtNumbers.objectLong(o);
    }
    @IsTest static void set12ObjectLong() {
        String got;
        try { got = set12ObjectLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set13ObjectDecimalAnswer() {
        Integer i = 1;
        return OvtNumbers.objectDecimal(i);
    }
    @IsTest static void set13ObjectDecimal() {
        String got;
        try { got = set13ObjectDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set14ObjectDecimalAnswer() {
        Long i = 1;
        return OvtNumbers.objectDecimal(i);
    }
    @IsTest static void set14ObjectDecimal() {
        String got;
        try { got = set14ObjectDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set15ObjectDecimalAnswer() {
        Double d = 1;
        return OvtNumbers.objectDecimal(d);
    }
    @IsTest static void set15ObjectDecimal() {
        String got;
        try { got = set15ObjectDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set16ObjectDoubleAnswer() {
        Integer i = 1;
        return OvtNumbers.objectDouble(i);
    }
    @IsTest static void set16ObjectDouble() {
        String got;
        try { got = set16ObjectDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set17ObjectDoubleAnswer() {
        Decimal d = 1;
        return OvtNumbers.objectDouble(d);
    }
    @IsTest static void set17ObjectDouble() {
        String got;
        try { got = set17ObjectDoubleAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set18IntegerDecimalAnswer() {
        Long i = 1;
        return OvtNumbers.integerDecimal(i);
    }
    @IsTest static void set18IntegerDecimal() {
        String got;
        try { got = set18IntegerDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set19IntegerDecimalAnswer() {
        Double i = 1;
        return OvtNumbers.integerDecimal(i);
    }
    @IsTest static void set19IntegerDecimal() {
        String got;
        try { got = set19IntegerDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set20IntegerDecimalAnswer() {
        return OvtNumbers.integerDecimal(1 + 1L);
    }
    @IsTest static void set20IntegerDecimal() {
        String got;
        try { got = set20IntegerDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set21IntegerDecimalAnswer() {
        return OvtNumbers.integerDecimal(1 + 1.0);
    }
    @IsTest static void set21IntegerDecimal() {
        String got;
        try { got = set21IntegerDecimalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set22IntegerObjectAnswer() {
        Long i = 1;
        return OvtNumbers.integerObject(i);
    }
    @IsTest static void set22IntegerObject() {
        String got;
        try { got = set22IntegerObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set23IntegerObjectAnswer() {
        Decimal i = 1;
        return OvtNumbers.integerObject(i);
    }
    @IsTest static void set23IntegerObject() {
        String got;
        try { got = set23IntegerObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set24IntegerTextAnswer() {
        Id i = '001000000000001AAA';
        return OvtNumbers.integerText(i);
    }
    @IsTest static void set24IntegerText() {
        String got;
        try { got = set24IntegerTextAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set26IdObjectAnswer() {
        String s = '001000000000001AAA';
        return OvtNumbers.idObject(s);
    }
    @IsTest static void set26IdObject() {
        String got;
        try { got = set26IdObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set27IdObjectAnswer() {
        return OvtNumbers.idObject('001000000000001AAA');
    }
    @IsTest static void set27IdObject() {
        String got;
        try { got = set27IdObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set28IdObjectAnswer() {
        String s = 'no id';
        return OvtNumbers.idObject(s);
    }
    @IsTest static void set28IdObject() {
        String got;
        try { got = set28IdObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set29IdIntegerAnswer() {
        String s = '001000000000001AAA';
        return OvtNumbers.idInteger(s);
    }
    @IsTest static void set29IdInteger() {
        String got;
        try { got = set29IdIntegerAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set30DateObjectAnswer() {
        Date d = Date.newInstance(2020, 1, 1);
        return OvtNumbers.dateObject(d);
    }
    @IsTest static void set30DateObject() {
        String got;
        try { got = set30DateObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set32TwoAnswer() {
        Object o = 'a';
        return OvtNumbers.two(o, 'b');
    }
    @IsTest static void set32Two() {
        String got;
        try { got = set32TwoAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set33TwoAnswer() {
        Object o = 'a';
        return OvtNumbers.two('b', o);
    }
    @IsTest static void set33Two() {
        String got;
        try { got = set33TwoAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set34TwoAnswer() {
        return OvtNumbers.two(null, 'b');
    }
    @IsTest static void set34Two() {
        String got;
        try { got = set34TwoAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set35ThreeAnswer() {
        Object o = 'a';
        return OvtNumbers.three('b', o);
    }
    @IsTest static void set35Three() {
        String got;
        try { got = set35ThreeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set36ThreeAnswer() {
        Object o = 'a';
        return OvtNumbers.three(o, o);
    }
    @IsTest static void set36Three() {
        String got;
        try { got = set36ThreeAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set39FacesAnswer() {
        OvtShape f = new OvtBoth();
        return OvtNumbers.faces(f);
    }
    @IsTest static void set39Faces() {
        String got;
        try { got = set39FacesAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set40FacesAnswer() {
        OvtShapeTwo f = new OvtBoth();
        return OvtNumbers.faces(f);
    }
    @IsTest static void set40Faces() {
        String got;
        try { got = set40FacesAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set41FaceObjectAnswer() {
        return OvtNumbers.faceObject(new OvtBoth());
    }
    @IsTest static void set41FaceObject() {
        String got;
        try { got = set41FaceObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set42FaceObjectAnswer() {
        Object o = new OvtBoth();
        return OvtNumbers.faceObject(o);
    }
    @IsTest static void set42FaceObject() {
        String got;
        try { got = set42FaceObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String set43FaceObjectAnswer() {
        OvtShapeTwo o = new OvtBoth();
        return OvtNumbers.faceObject(o);
    }
    @IsTest static void set43FaceObject() {
        String got;
        try { got = set43FaceObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
