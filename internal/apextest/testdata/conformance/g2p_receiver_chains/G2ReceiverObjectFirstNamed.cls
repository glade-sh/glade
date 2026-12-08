public class G2ReceiverObjectFirstNamed {
    public static void probe() {
        Object lastDate = Date.today();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
