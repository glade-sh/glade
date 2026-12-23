public virtual class UqvX {
    public enum Method { GET, POST }
    public enum Kind { A, B }
    public enum Mode { C }
    protected String method;
    public String kind;
    private Mode mode;
    public UqvX setMethod(Method m) { this.method = m.name(); return this; }
    public UqvX setKind(Kind k) { return this; }
}
