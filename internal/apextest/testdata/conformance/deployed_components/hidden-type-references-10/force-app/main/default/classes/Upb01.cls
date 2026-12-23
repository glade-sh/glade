public class Upb01 {
    UpbHost held = new UpbHost();
    UpbHost made = new UpbHost().state('x');
    UpbHost again = held.state('x');
    static UpbHost shared = UpbHost.cache();
    public void run(UpbHost h) {
        h.state('x');
        h.state('x').builder();
        UpbHost.cache();
        UpbHost g = h.builder();
        this.held.state('x');
        held . state('x') . builder();
        g = UpbHost.cache().builder();
        Integer i = h.active() + 1;
        i = g?.active();
        List<Account> l = [SELECT Id FROM Account LIMIT :h.active()];
        if (h.active() == 1) { return; }
    }
}
