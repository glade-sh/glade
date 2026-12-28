public class HitSeen {
    public static Boolean active=false;
    public static String kind;
    public static Integer startHeap,beforeSave,afterSave,entry,keptHeap;
    public static List<Account> kept;
    public static List<Integer> figures=new List<Integer>();
    public static List<Integer> inside=new List<Integer>();
    public static String report(Integer a) {
        active=false;
        String s='H|'+(beforeSave-startHeap);
        for(Integer x:figures) s+='|'+(x-startHeap);
        s+='|'+(a-startHeap);
        for(Integer x:inside) s+='|'+(x-startHeap);
        if(entry!=null) s+='|entry='+ (entry-startHeap);
        if(keptHeap!=null) s+='|kept='+ (keptHeap-startHeap);
        return s;
    }
}

