trigger HeldScope on Account (before insert) {
    String mode = Trigger.new[0].Name;
    Integer answer() { return 42; }
    String label = 'held';
    String prop { get { return 'get'; } }
    class Snapshot implements Keep.Reader {
        public String read(Integer part) {
            if (part == 0) return '' + answer();
            if (part == 1) return label;
            if (part == 2) return prop;
            Integer zero = 1 / 0;
            return 'unused';
        }
    }
    if (mode == 'retain' || mode == 'queue') {
        Keep.saved = new Snapshot();
        Keep.items.add(Keep.saved);
        Keep.log = Keep.saved.read(0) + ':' + Keep.saved.read(1) + ':' + Keep.saved.read(2);
        if (mode == 'queue') System.enqueueJob(new Keep.Work(Keep.saved));
    }
}
