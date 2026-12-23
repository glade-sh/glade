public class CtrOuter {
    public class Nested {
        public String obs() {
            Integer rly = 0; Integer other = 0;
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                if (n == 'RlyLwc' || n == 'RlyAura') rly++;
                if (n == 'RlyOtherLwc') other++;
            }
        }
        return 'rly=' + rly + ' other=' + other;
        }
    }
}
