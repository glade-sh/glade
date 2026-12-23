public class Upd01 extends UpbOuter {
    UpbOuter other = new UpbOuter();
    public Integer read = other.total;
    public void run(List<UpbOuter> l) {
        l[0].total = 1;
        Integer i = l[0].total;
        i = this . other . total;
        i = other.total.intValue();
        i = UpbOuter.count;
        UpbOuter.count += 1;
        other.total++;
        super.total = 1;
        i = super.total;
        l[0].state = null;
        String s = other.total;
        other.total = 'a';
        List<Account> a = [SELECT Id FROM Account LIMIT :other.total];
        Object o = [SELECT Id FROM Account LIMIT :total];
        total.nope();
        total();
    }
    public class Sub {
        public void run() { Integer i = count; }
    }
}
