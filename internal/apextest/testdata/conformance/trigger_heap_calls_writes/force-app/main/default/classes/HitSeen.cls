public class HitSeen {
    public static Boolean active = false;
    public static Boolean refuse = false;
    public static List<Integer> figures = new List<Integer>();
    public static List<String> calls = new List<String>();
    public static String action;
    public static Integer startHeap;
    public static List<Integer> writes = new List<Integer>();
    public static String report(Integer b, Integer a) {
        active=false;
        String s='H|'+(b-startHeap);
        for(Integer x:figures) s+='|'+(x-startHeap);
        s+='|'+(a-startHeap);
        for(Integer x:writes) s+='|'+(x-startHeap);
        return s;
    }
}
