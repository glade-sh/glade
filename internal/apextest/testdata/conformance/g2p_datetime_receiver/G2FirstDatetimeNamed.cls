public class G2FirstDatetimeNamed {
    public static void probe() {
        Datetime lastDate = Datetime.newInstance(0L);
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
