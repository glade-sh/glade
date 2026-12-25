public class OvNumberSub extends OvNumberBase {
    public String told(Long what) { return 'sub long'; }
    public String rows(List<SObject> what) { return 'sub records'; }
    public String record(SObject what) { return 'sub record'; }
    public String exact(Decimal what) { return 'sub decimal'; }
    public String viaThis() { return this.told(1); }
    public String plain() { return told(1); }
    public String plainRows() { return rows(new List<Account>()); }
}
