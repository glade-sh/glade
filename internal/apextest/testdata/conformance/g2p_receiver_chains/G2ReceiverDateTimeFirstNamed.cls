public class G2ReceiverDateTimeFirstNamed {
    public static void probe() {
        Datetime lastDate = Datetime.now();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
