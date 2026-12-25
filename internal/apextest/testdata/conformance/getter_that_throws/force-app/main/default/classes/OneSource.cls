public virtual class OneSource {
    // asked counts the getters, called the methods. A shy getter throws the first time it runs, a boom getter every time.
    public static Integer asked = 0;
    public static Integer called = 0;
    public static Integer amount = 1;
    public String name = 'name';
    public OneSource part;
    public static void breaks() { asked++; throw new IllegalArgumentException('ask ' + asked); }
    public static void shyly() { asked++; if (asked == 1) { throw new IllegalArgumentException('ask 1'); } }
    public static OneSource shy { get { shyly(); return new OneSource(); } }
    public static OneSource boom { get { breaks(); return null; } }
    public static OneSource none { get { asked++; return null; } }
    public static OneSource good { get { asked++; return new OneSource(); } }
    public static String shyText { get { shyly(); return ' text '; } }
    public static String boomText { get { breaks(); return null; } }
    public static String noneText { get { asked++; return null; } }
    public static String goodText { get { asked++; return ' text '; } }
    public static List<String> shyList { get { shyly(); return new List<String>{ 'a' }; } }
    public static List<String> boomList { get { breaks(); return null; } }
    public static List<String> noneList { get { asked++; return null; } }
    public static List<String> goodList { get { asked++; return new List<String>{ 'a' }; } }
    public static Map<String, String> shyMap { get { shyly(); return new Map<String, String>{ 'a' => 'b' }; } }
    public static Map<String, String> boomMap { get { breaks(); return null; } }
    public static Map<String, String> noneMap { get { asked++; return null; } }
    public static Map<String, String> goodMap { get { asked++; return new Map<String, String>{ 'a' => 'b' }; } }
    public static Account shyAccount { get { shyly(); return new Account(Name = 'n'); } }
    public static Account boomAccount { get { breaks(); return null; } }
    public static Account noneAccount { get { asked++; return null; } }
    public static Account goodAccount { get { asked++; return new Account(Name = 'n'); } }
    public static Integer shyNumber { get { shyly(); return amount; } set { amount = value; } }
    public static Integer boomNumber { get { breaks(); return 0; } }
    public static Integer goodNumber { get { asked++; return 0; } }
    public static Account storedAccount { get; set; }
    public static Account fieldAccount;
    public Account iNoneAccount { get { asked++; return null; } }
    public Account nullAccount;
    public Account autoAccount { get; set; }
    public Account getOwnAccount() { return nullAccount; }
    public String thisRecord() { return this.nullAccount.Name; }
    public String bareRecord() { return nullAccount.Name; }
    public static String bareStaticRecord() { return fieldAccount.Name; }
    public static Account getNoneAccount() { asked++; return null; }
    public static String shySet { get; set { shyly(); shySet = value; } }
    public OneSource iShy { get { shyly(); return new OneSource(); } }
    public OneSource iBoom { get { breaks(); return null; } }
    public OneSource iNone { get { asked++; return null; } }
    public OneSource iGood { get { asked++; return new OneSource(); } }
    public String iShyText { get { shyly(); return ' text '; } }
    public String iBoomText { get { breaks(); return null; } }
    public String iNoneText { get { asked++; return null; } }
    public String iGoodText { get { asked++; return ' text '; } }
    public static OneSource getShy() { shyly(); return new OneSource(); }
    public static String getShyText() { shyly(); return 'text'; }
    public static OneSource getBoom() { breaks(); return null; }
    public static OneSource getNone() { asked++; return null; }
    public String told() { called++; return 'told'; }
    public String fails() { called++; throw new IllegalArgumentException('call ' + called); }
    public void voidFails() { called++; throw new IllegalArgumentException('call ' + called); }
    public String shyMethod() { called++; if (called == 1) { throw new IllegalArgumentException('call 1'); } return 'second call'; }
    public OneSource self() { asked++; return this; }
    public String takes(OneSource given) { called++; return 'with'; }
    public String withText(String given) { called++; return 'with'; }
    public String thisCall() { return this.iShy.told(); }
    public String bareCall() { return iShy.told(); }
    public String thisField() { return this.iShy.name; }
    public static String bareStatic() { return shy.told(); }
    public static String ownStatic() { return OneSource.shy.told(); }
    public static String bareText() { return '' + shyText.length(); }
    public class Part { public OneSource shyPart { get { OneSource.shyly(); return new OneSource(); } } }
}
