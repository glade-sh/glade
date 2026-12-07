public class G6Date25V67Named {
    public static void probe() {
        Object lastDate = Date.today();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
