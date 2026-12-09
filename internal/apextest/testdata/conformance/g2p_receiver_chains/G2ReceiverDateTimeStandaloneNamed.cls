public class G2ReceiverDateTimeStandaloneNamed {
    public static void probe() {
        Datetime lastDate = Datetime.now();
        Long result = lastDate.addDays(2).getTime();
    }
}
