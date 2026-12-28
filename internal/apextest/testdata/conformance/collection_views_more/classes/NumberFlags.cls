public class NumberFlags {
    public static String inspect(Object n) {
        return 'Integer='+(n instanceof Integer)+'|Long='+(n instanceof Long)
            +'|Decimal='+(n instanceof Decimal)+'|Double='+(n instanceof Double);
    }
}
