public class HolTypedListHolWish {
    public static HolTypedListHolWish kept;
    public static List<HolWish> common;
    public List<HolWish> typed;
    public Object loosely;
    public static void start() { common = new List<HolWish>{ new HolWish() }; kept = new HolTypedListHolWish(); kept.loosely = common; }
    public static void viaObject() { ((List<HolWish>) kept.loosely).add(new HolWish()); }
    public static void viaStatic() { common.add(new HolWish()); }
}
