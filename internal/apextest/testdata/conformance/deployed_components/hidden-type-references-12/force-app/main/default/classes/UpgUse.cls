public class UpgUse extends UpgBase {
    public void run(UpgBase b) {
        List<Account> a = [SELECT Id FROM Account WHERE Name = :prop];
        String s = prop;
        prop = 'a';
        s = b.prop;
        Integer i = b.prop;
        b.prop = 'a';
        b.prop += 'a';
        i = b.total;
        s = 'a' + b.total;
        s = String.valueOf(b.total);
        s = Integer.valueOf(b.total);
        String t = Integer.valueOf(b.total);
        String u = b.total + 1;
        total++;
        b.total--;
        ++b.total;
        --total;
    }
    public String back(UpgBase b) { return b.total; }
}
