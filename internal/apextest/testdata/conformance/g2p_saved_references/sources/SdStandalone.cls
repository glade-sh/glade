public class SdStandalone {
    public static void run() {
        Long value = SdProvider.moment().addDays(2).getTime();
    }
}
