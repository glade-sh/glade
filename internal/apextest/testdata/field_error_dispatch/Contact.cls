public class Contact {
    public Helper lastName;
    public class Helper {
        public String value;
        public void addError(String s) { value = s; }
    }
    public void record(String s) { this.lastName?.addError(s); }
    public static String inspect() {
        Contact a = new Contact();
        a.record('ignored');
        a.lastName = new Contact.Helper();
        a.lastName?.addError('first');
        String first = a.lastName.value;
        a.record('second');
        String second = a.lastName.value;
        a.lastName.addError('third');
        String third = a.lastName.value;
        (a).lastName.addError('fourth');
        return first + ',' + second + ',' + third + ',' + a.lastName.value;
    }
}
