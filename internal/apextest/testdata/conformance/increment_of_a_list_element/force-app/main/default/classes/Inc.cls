public class Inc {
    public static Integer asked = 0;
    public static List<Integer> plain = new List<Integer>{ 1, 5 };
    public static List<Integer> auto { get; set; }
    static List<Integer> kept = new List<Integer>{ 1, 5 };
    public static List<Integer> getter { get { asked++; return kept; } }
    public static List<Integer> none { get { asked++; return null; } }
    public static List<Integer> fresh { get { asked++; return new List<Integer>{ 1, 5 }; } }
    public static Map<String, List<Integer>> lists = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
    public static List<List<Integer>> nested = new List<List<Integer>>{ new List<Integer>{ 1, 5 } };
    public static List<Decimal> decimals = new List<Decimal>{ 1.5 };
    public static List<Double> doubles = new List<Double>{ 1.5 };
    public static List<Long> longs = new List<Long>{ 1L };
    public static List<Integer> holes = new List<Integer>{ null, 5 };
    public static List<Account> records = new List<Account>{ new Account(NumberOfEmployees = 1) };
    public static List<Inc> many = new List<Inc>();
    public static Inc one { get { asked++; return many[0]; } }
    public static Account recordGetter { get { asked++; return records[0]; } }
    public Inc ownOne { get { asked++; return this; } }
    public Integer ownN { get { asked++; return n; } set { asked += 10; n = value; } }
    public static Inc getOne() {
        asked++;
        return many[0];
    }
    public List<Integer> own = new List<Integer>{ 1, 5 };
    public Integer n = 1;
    public List<Integer> ownAuto { get; set; }
    public List<Integer> ownGetter { get { asked++; return kept; } }
    public Inc() {
        ownAuto = new List<Integer>{ 1, 5 };
        many = new List<Inc>{ this };
    }
    public static List<Integer> getKept() {
        asked++;
        return kept;
    }
    public static Integer index() {
        asked++;
        return 0;
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage();
    }
    public void ownInside0() {
        own[1]++;
    }
    public void ownInside1() {
        own[1]--;
    }
    public void ownInside2() {
        ++own[1];
    }
    public void ownInside3() {
        --own[1];
    }
    public void ownInside4() {
        own[1] += 2;
    }
    public void ownInside5() {
        own[1] -= 2;
    }
    public void ownInside6() {
        own[1] = 7;
    }
    public void thisInside0() {
        this.own[1]++;
    }
    public void thisInside1() {
        this.own[1]--;
    }
    public void thisInside2() {
        ++this.own[1];
    }
    public void thisInside3() {
        --this.own[1];
    }
    public void thisInside4() {
        this.own[1] += 2;
    }
    public void thisInside5() {
        this.own[1] -= 2;
    }
    public void thisInside6() {
        this.own[1] = 7;
    }
    public void ownGetterInside0() {
        ownGetter[0]++;
    }
    public void ownGetterInside1() {
        ownGetter[0]--;
    }
    public void ownGetterInside2() {
        ++ownGetter[0];
    }
    public void ownGetterInside3() {
        --ownGetter[0];
    }
    public void ownGetterInside4() {
        ownGetter[0] += 2;
    }
    public void ownGetterInside5() {
        ownGetter[0] -= 2;
    }
    public void ownGetterInside6() {
        ownGetter[0] = 7;
    }
    public void thisGetterInside0() {
        this.ownGetter[0]++;
    }
    public void thisGetterInside1() {
        this.ownGetter[0]--;
    }
    public void thisGetterInside2() {
        ++this.ownGetter[0];
    }
    public void thisGetterInside3() {
        --this.ownGetter[0];
    }
    public void thisGetterInside4() {
        this.ownGetter[0] += 2;
    }
    public void thisGetterInside5() {
        this.ownGetter[0] -= 2;
    }
    public void thisGetterInside6() {
        this.ownGetter[0] = 7;
    }
    public static void staticInside0() {
        plain[1]++;
    }
    public static void staticInside1() {
        plain[1]--;
    }
    public static void staticInside2() {
        ++plain[1];
    }
    public static void staticInside3() {
        --plain[1];
    }
    public static void staticInside4() {
        plain[1] += 2;
    }
    public static void staticInside5() {
        plain[1] -= 2;
    }
    public static void staticInside6() {
        plain[1] = 7;
    }
    public static void staticGetterInside0() {
        getter[0]++;
    }
    public static void staticGetterInside1() {
        getter[0]--;
    }
    public static void staticGetterInside2() {
        ++getter[0];
    }
    public static void staticGetterInside3() {
        --getter[0];
    }
    public static void staticGetterInside4() {
        getter[0] += 2;
    }
    public static void staticGetterInside5() {
        getter[0] -= 2;
    }
    public static void staticGetterInside6() {
        getter[0] = 7;
    }
    public void indexInside0() {
        own[index()]++;
    }
    public void indexInside1() {
        own[index()]--;
    }
    public void indexInside2() {
        ++own[index()];
    }
    public void indexInside3() {
        --own[index()];
    }
    public void indexInside4() {
        own[index()] += 2;
    }
    public void indexInside5() {
        own[index()] -= 2;
    }
    public void indexInside6() {
        own[index()] = 7;
    }
}
