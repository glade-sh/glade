public class G2StandaloneObjectNamed {
    public static void probe() {
        Object lastDate = Date.today();
        Long result = lastDate.addDays(2).getTime();
    }
}
