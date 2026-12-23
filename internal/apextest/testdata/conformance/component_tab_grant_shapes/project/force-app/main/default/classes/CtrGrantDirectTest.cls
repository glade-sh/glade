@IsTest private class CtrGrantDirectTest {
    static String local() {
        Map<String, Integer> c = new Map<String, Integer>{'ao' => 0, 'to' => 0, 'ot' => 0, 'fu' => 0, 'rly' => 0};
        for (Schema.DescribeTabSetResult app : Schema.describeTabs()) {
            for (Schema.DescribeTabResult tab : app.getTabs()) {
                String n = tab.getName();
                String k = n.startsWith('CtrAo') ? 'ao' : n.startsWith('CtrTo') ? 'to' : n.startsWith('CtrOt') ? 'ot' : n.startsWith('CtrFu') ? 'fu' : (n == 'RlyLwc' || n == 'RlyAura') ? 'rly' : null;
                if (k != null) c.put(k, c.get(k) + 1);
            }
        }
        return 'ao=' + c.get('ao') + ' to=' + c.get('to') + ' ot=' + c.get('ot') + ' fu=' + c.get('fu') + ' rly=' + c.get('rly');
    }
    @IsTest static void probe() { System.assertEquals('ao=0 to=0 ot=1 fu=2 rly=0', local(), 'OBS directPartialGrants'); }
}
