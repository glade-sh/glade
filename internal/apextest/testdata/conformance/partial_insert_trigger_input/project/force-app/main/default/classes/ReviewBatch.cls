public class ReviewBatch {
public static List<Integer> befores = new List<Integer>();
public static List<Integer> afters = new List<Integer>();
public static String obs(List<Database.SaveResult> saves, List<SObject> rows) {
    List<String> failures=new List<String>();
    Integer successes=0;
    for (Integer i=0;i<saves.size();i++) {
        if (saves[i].isSuccess()) { successes++; } else { failures.add(i+'='+saves[i].getErrors()[0].getStatusCode()+':'+saves[i].getErrors()[0].getMessage()); }
    }
    String aliases = '';
    if(rows.size()==3) {
        aliases='|first='+ (rows[0].Id == saves[0].getId())+'|last='+(rows[0].Id == saves[2].getId())+'|distinct='+(saves[0].getId()!=saves[2].getId());
    }
    return 'saved='+successes+'/'+saves.size()+'|failures='+failures+'|before='+befores+'|after='+afters+aliases;
}
}