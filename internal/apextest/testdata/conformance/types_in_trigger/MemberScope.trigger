trigger MemberScope on Account (before insert) {
    static Integer count;
    String label = Trigger.new[0].Name;
    static Integer total {
        get { if (total == null) total = 0; return total; }
        set { total = value; }
    }
    String suffix() { return label + ':' + count + ':' + total; }
    interface Reader { String read(); }
    public with sharing class Snapshot implements Reader {
        public String read() {
            count = count == null ? 1 : count + 1;
            total += Trigger.size;
            label += '!';
            return suffix();
        }
        public Integer unused() {
            return 0;
        }
    }
    Object item = new Snapshot();
    Reader reader = (Reader)item;
    String first = reader.read();
    if (Trigger.new[0].Name == 'outer') insert new Account(Name = 'nested');
    MemberLog.lines.add(first + '/' + reader.read() + '/' + (item instanceof Snapshot));
}
