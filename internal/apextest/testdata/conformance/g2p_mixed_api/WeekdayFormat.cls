public class WeekdayFormat {
    public static String observed() {
        return Datetime.newInstanceGmt(1500, 2, 28, 12, 0, 0).format('E|EE|EEE|EEEE|EEEEE|u', 'GMT');
    }
}
