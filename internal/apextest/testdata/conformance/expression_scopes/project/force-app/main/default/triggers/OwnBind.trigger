trigger OwnBind on Account (before insert) {
    static void bump(List<Integer> xs) { ++xs[0]; }
    String pattern = Trigger.new[0].Name;
    List<Integer> counts = new List<Integer>{0};
    bump(counts);
    if (counts[0] == 1) {
        List<Account> hits = [SELECT Id FROM Account WHERE Name = :this.pattern];
        for (Account a : Trigger.new) a.Description = String.valueOf(hits.size());
    }
}
