public virtual class UvnHost {
    private virtual class Hid {
        Integer z;
        Integer zp { get; set; }
        Integer zm() { return 1; }
        private Integer pm() { return 1; }
        protected Integer pr;
        protected Integer prm() { return 1; }
        public Integer half { get; private set; }
        @TestVisible Integer tz;
        @TestVisible private Integer tm() { return 1; }
        public Integer ok;
    }
    public virtual class Seen {
        Integer z;
        Integer zm() { return 1; }
        private Integer p;
        protected Integer pr;
        @TestVisible Integer tz;
    }
    @TestVisible private Hid priv;
    @TestVisible private static Hid stat;
    @TestVisible private Seen seen;
    Integer z;
    Integer zm() { return 1; }
}
