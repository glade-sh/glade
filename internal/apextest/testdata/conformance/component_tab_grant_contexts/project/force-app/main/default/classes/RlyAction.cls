public class RlyAction {
    public static String last;
    @InvocableMethod(label='Rly observe')
    public static List<String> run() {
        Integer rly = 0; Integer other = 0;
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                if (n == 'RlyLwc' || n == 'RlyAura') rly++;
                if (n == 'RlyOtherLwc') other++;
            }
        }
        last = 'rly=' + rly + ' other=' + other; return new List<String>{last};
    }
}
