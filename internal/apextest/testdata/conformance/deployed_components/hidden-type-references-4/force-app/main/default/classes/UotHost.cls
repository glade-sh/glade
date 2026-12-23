public virtual class UotHost {
    private class Hid { public Integer x; public Hid next; public Integer y() { return 1; } }
    private enum Hue { RED, BLUE }
    private interface Face { void go(); }
    @TestVisible private class Tv { public Integer x; }
    public Hid pub;
    public Hue hue;
    public Face face;
    public Tv tv;
    public List<Hid> many;
    public Map<String, Hid> named;
    public UotHost other;
    public static UotHost self;
    public static Hid stat;
    protected Hid prot;
    public UotHost me() { return this; }
    public List<Hid> all() { return null; }
    public static void two(Hid a, Integer b) {}
    public UotHost() {}
    public UotHost(Hid h) {}
}
