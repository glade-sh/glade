public with sharing class TcrWith {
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
}
