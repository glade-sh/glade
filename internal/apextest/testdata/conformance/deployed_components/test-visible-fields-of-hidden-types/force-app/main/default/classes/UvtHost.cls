public virtual class UvtHost {
    private class Hid {
        public Integer x;
        public Map<String, Object> m = new Map<String, Object>();
        public Hid next;
        public Integer y() { return 1; }
        private Integer p;
        @TestVisible private Integer t;
    }
    private enum Hue { RED }
    @TestVisible private final Hid priv = new Hid();
    @TestVisible private static Hid stat;
    @TestVisible protected Hid prot;
    @TestVisible private Hid prop { get; set; }
    @TestVisible private List<Hid> many;
    @TestVisible private Map<String, Hid> named;
    @TestVisible private Hue hue;
    @TestVisible public Hid tpub;
    public Hid pub;
    @TestVisible private Hid make() { return null; }
    @TestVisible private static Hid smake() { return null; }
    @TestVisible private void eat(Hid h) {}
    @TestVisible private static final UvtHost SELF = new UvtHost();
    @TestVisible private UvtHost() {}
}
