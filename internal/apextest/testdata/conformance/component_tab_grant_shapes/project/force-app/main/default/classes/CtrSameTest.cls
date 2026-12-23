@IsTest private class CtrSameTest {
    static String local() {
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
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', local(), 'OBS sameTestClassHelper'); }
}
