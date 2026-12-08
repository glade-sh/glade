public class F16Neighbor68 {
    public F16Neighbor68() {}
    public F16Neighbor68(String op) {
        if (op == 'quote') {
            String value = null;
            String result = Pattern.quote(value);
        }
        if (op == 'find') {
            Matcher m = Pattern.compile('x').matcher('x');
            Integer start = null;
            Boolean result = m.find(start);
        }
        if (op == 'json') {
            JSONGenerator writer = JSON.createGenerator(false);
            writer.close();
            writer.writeNull();
        }
    }
    public static void quoteFault() {
        String value = null;
        String result = Pattern.quote(value);
    }
    public void quoteInstance() {
        String value = null;
        String result = Pattern.quote(value);
    }
    public String quoteValue {
        get {
            String value = null;
            String result = Pattern.quote(value);
            return 'unreached';
        }
    }
    public static void quoteOuter() {
        quoteFault();
    }
    public static void findFault() {
        Matcher m = Pattern.compile('x').matcher('x');
        Integer start = null;
        Boolean result = m.find(start);
    }
    public void findInstance() {
        Matcher m = Pattern.compile('x').matcher('x');
        Integer start = null;
        Boolean result = m.find(start);
    }
    public String findValue {
        get {
            Matcher m = Pattern.compile('x').matcher('x');
            Integer start = null;
            Boolean result = m.find(start);
            return 'unreached';
        }
    }
    public static void findOuter() {
        findFault();
    }
    public static void jsonFault() {
        JSONGenerator writer = JSON.createGenerator(false);
        writer.close();
        writer.writeNull();
    }
    public void jsonInstance() {
        JSONGenerator writer = JSON.createGenerator(false);
        writer.close();
        writer.writeNull();
    }
    public String jsonValue {
        get {
            JSONGenerator writer = JSON.createGenerator(false);
            writer.close();
            writer.writeNull();
            return 'unreached';
        }
    }
    public static void jsonOuter() {
        jsonFault();
    }
}
