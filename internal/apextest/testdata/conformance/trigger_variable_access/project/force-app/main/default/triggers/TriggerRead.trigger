trigger TriggerRead on Account (before insert) {
    String n = Trigger.new[0].Name;
    static void bump(List<Integer> xs) { ++xs[0]; }
    if (n == 'plain') {
        List<Account> a = [SELECT Id FROM Account WHERE Name = :n];
        System.assertEquals(0, a.size());
    }
    if (n == 'qualified') {
        List<Account> a = [SELECT Id FROM Account WHERE Name = :this.n];
        System.assertEquals(0, a.size());
    }
    if (n == 'field') System.assertEquals(n, this.n);
    if (n == 'method') {
        List<Integer> ns = new List<Integer>{0};
        bump(ns);
        System.assertEquals(1, ns[0]);
    }
    if (n == 'write') {
        this.n = 'changed';
        System.assertEquals('changed', n);
    }
}
