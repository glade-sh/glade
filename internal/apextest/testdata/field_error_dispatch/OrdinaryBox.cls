public class OrdinaryBox {
    public Helper sink;
    public class Helper {
        public String value;
        public void addError(String s) { value = s; }
    }
    public void record(String s) { this.sink?.addError(s); }
    public static String inspect() {
        OrdinaryBox a = new OrdinaryBox();
        a.record('ignored');
        a.sink = new OrdinaryBox.Helper();
        a.sink?.addError('first');
        String first = a.sink.value;
        a.record('second');
        String second = a.sink.value;
        a.sink.addError('third');
        String third = a.sink.value;
        (a).sink.addError('fourth');
        return first + ',' + second + ',' + third + ',' + a.sink.value;
    }
}
