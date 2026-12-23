public virtual class UpbHost {
    private enum State { A }
    private State state;
    private static State cache;
    private State builder;
    protected State active;
    public State open;
    public static State openStatic;
    private Integer plain;
    public UpbHost state(String s) { return this; }
    public static UpbHost cache() { return null; }
    public UpbHost builder() { return this; }
    public virtual Integer active() { return 1; }
}
