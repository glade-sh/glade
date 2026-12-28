public class ViewRead {
    public static String kind(Object x) {
        if(x==null) return 'null';
        return String.valueOf(x)+'[Integer='+ (x instanceof Integer)+',Long='+(x instanceof Long)+',Decimal='+(x instanceof Decimal)+',Double='+(x instanceof Double)+',String='+(x instanceof String)+',Id='+(x instanceof Id)+']';
    }
    public static String err(Exception e){ return e.getTypeName()+': '+e.getMessage(); }
    public static String show(Object x) { try { return JSON.serialize(x); } catch(Exception e){ return err(e); } }
}
