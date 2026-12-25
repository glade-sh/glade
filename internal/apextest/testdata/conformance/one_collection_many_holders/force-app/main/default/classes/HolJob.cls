public class HolJob implements Queueable {
    public static List<Integer> kept;
    public static Object keptObject;
    public static List<HolRow__c> rows;
    public static List<HolRow__c> triggerRows;
    public static Boolean active = false;
    public static String trail = '';
    public List<Integer> first;
    public Object second;
    public HolJob(List<Integer> given) { first = given; second = given; }
    public void execute(QueueableContext context) { first.add(9); trail += 'first ' + first + ' second ' + second + ' static ' + kept; }
}
