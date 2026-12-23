public class TcrHelper {
    public static String lastValue;
    public static String obs() {
        Integer rly = 0; Integer other = 0; Integer two = 0;
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                if (n == 'RlyLwc' || n == 'RlyAura') rly++;
                if (n == 'RlyOtherLwc') other++;
                if (n == 'TcrLwcTwo') two++;
            }
        }
        return 'rly=' + rly + ' other=' + other + ' two=' + two;
    }
    @TestVisible private static String hidden() {
        Integer rly = 0; Integer other = 0; Integer two = 0;
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                if (n == 'RlyLwc' || n == 'RlyAura') rly++;
                if (n == 'RlyOtherLwc') other++;
                if (n == 'TcrLwcTwo') two++;
            }
        }
        return 'rly=' + rly + ' other=' + other + ' two=' + two;
    }
    public String inst() {
        Integer rly = 0; Integer other = 0; Integer two = 0;
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                if (n == 'RlyLwc' || n == 'RlyAura') rly++;
                if (n == 'RlyOtherLwc') other++;
                if (n == 'TcrLwcTwo') two++;
            }
        }
        return 'rly=' + rly + ' other=' + other + ' two=' + two;
    }
    public static String outer() { return obs(); }
}
