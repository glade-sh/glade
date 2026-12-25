public class OvtNumbers {
    public static String longDecimal(Decimal given) { return 'Decimal'; }
    public static String longDecimal(Long given) { return 'Long'; }
    public static String longDouble(Double given) { return 'Double'; }
    public static String longDouble(Long given) { return 'Long'; }
    public static String decimalDouble(Decimal given) { return 'Decimal'; }
    public static String decimalDouble(Double given) { return 'Double'; }
    public static String objectLong(Object given) { return 'Object'; }
    public static String objectLong(Long given) { return 'Long'; }
    public static String objectDecimal(Object given) { return 'Object'; }
    public static String objectDecimal(Decimal given) { return 'Decimal'; }
    public static String objectDouble(Object given) { return 'Object'; }
    public static String objectDouble(Double given) { return 'Double'; }
    public static String integerDecimal(Integer given) { return 'Integer'; }
    public static String integerDecimal(Decimal given) { return 'Decimal'; }
    public static String integerObject(Integer given) { return 'Integer'; }
    public static String integerObject(Object given) { return 'Object'; }
    public static String integerText(Integer given) { return 'Integer'; }
    public static String integerText(String given) { return 'String'; }
    public static String idObject(Id given) { return 'Id'; }
    public static String idObject(Object given) { return 'Object'; }
    public static String idInteger(Id given) { return 'Id'; }
    public static String idInteger(Integer given) { return 'Integer'; }
    public static String dateObject(Datetime given) { return 'Datetime'; }
    public static String dateObject(Object given) { return 'Object'; }
    public static String two(Object first, String second) { return 'Object,String'; }
    public static String two(String first, Object second) { return 'String,Object'; }
    public static String three(Object first, Object second) { return 'Object,Object'; }
    public static String three(String first, String second) { return 'String,String'; }
    public static String faces(OvtShape given) { return 'Face'; }
    public static String faces(OvtShapeTwo given) { return 'FaceTwo'; }
    public static String faceObject(OvtShape given) { return 'Face'; }
    public static String faceObject(Object given) { return 'Object'; }
}
