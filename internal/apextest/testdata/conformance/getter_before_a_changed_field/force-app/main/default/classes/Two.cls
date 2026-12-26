public virtual class Two {
    // same gives one object at every run, fresh a new one, boom throws at every run, first only at the first,
    // second only at the second, none gives null, nullSecond null at the second run.
    public static String mode = 'same';
    public static Integer asked = 0;
    public static String log = '';
    public static Two kept = new Two();
    static Integer numberKept = 1;
    public Integer n = 1;
    public Decimal d = 1.5;
    public String text = 'a';
    public Two next;
    public Two nextAuto { get; set; }
    public Integer auto { get; set; }
    public List<Integer> numbers = new List<Integer>{ 1 };
    public List<Two> many;
    public Map<String, Two> named;
    public Account record = new Account(NumberOfEmployees = 1, Name = 'a');
    public static Two autoStatic { get; set; }
    public static Integer numberAuto { get; set; }
    public static Two lazy {
        get {
            log += 'lazy ';
            if (lazy == null) {
                lazy = new Two();
            }
            return lazy;
        }
        private set;
    }
    public Two() {
        auto = 1;
    }
    static Two answer(String name) {
        asked++;
        log += name + ' ';
        if (mode == 'boom' || (mode == 'first' && asked == 1) || (mode == 'second' && asked == 2)) {
            throw new IllegalArgumentException('ask ' + asked);
        }
        if (mode == 'none' || (mode == 'nullSecond' && asked == 2)) {
            return null;
        }
        return mode == 'fresh' ? filled(new Two()) : kept;
    }
    static Two filled(Two t) {
        t.next = new Two();
        t.nextAuto = new Two();
        t.many = new List<Two>{ new Two() };
        t.named = new Map<String, Two>{ 'k' => new Two() };
        return t;
    }
    public static void start(String how) {
        mode = how;
        asked = 0;
        log = '';
        numberKept = 1;
        numberAuto = 1;
        kept = filled(new Two());
        autoStatic = kept;
    }
    public static Two one { get { return answer('one'); } }
    public Two own { get { return answer('own'); } }
    public static Two getOne() {
        return answer('getOne');
    }
    public Two self() {
        log += 'self ';
        return this;
    }
    public static Account row { get { return answer('row').record; } }
    public static Integer amount { get { answer('amount'); return numberKept; } set { log += 'set '; numberKept = value; } }
    public Integer ownAmount { get { answer('ownAmount'); return n; } set { log += 'setOwn '; n = value; } }
    public static Integer value() {
        log += 'value ';
        return 5;
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage();
    }
    public static Integer number() {
        return numberKept;
    }
    public static void unqualifiedStaticGetter0() {
        one.n++;
    }
    public static void unqualifiedStaticGetter1() {
        one.n--;
    }
    public static void unqualifiedStaticGetter2() {
        ++one.n;
    }
    public static void unqualifiedStaticGetter3() {
        --one.n;
    }
    public static void unqualifiedStaticGetter4() {
        one.n += Two.value();
    }
    public static void unqualifiedStaticGetter5() {
        one.n -= Two.value();
    }
    public static void unqualifiedStaticGetter6() {
        one.n = Two.value();
    }
    public void unqualifiedOwnGetter0() {
        own.n++;
    }
    public void unqualifiedOwnGetter1() {
        own.n--;
    }
    public void unqualifiedOwnGetter2() {
        ++own.n;
    }
    public void unqualifiedOwnGetter3() {
        --own.n;
    }
    public void unqualifiedOwnGetter4() {
        own.n += Two.value();
    }
    public void unqualifiedOwnGetter5() {
        own.n -= Two.value();
    }
    public void unqualifiedOwnGetter6() {
        own.n = Two.value();
    }
    public void thisOwnGetter0() {
        this.own.n++;
    }
    public void thisOwnGetter1() {
        this.own.n--;
    }
    public void thisOwnGetter2() {
        ++this.own.n;
    }
    public void thisOwnGetter3() {
        --this.own.n;
    }
    public void thisOwnGetter4() {
        this.own.n += Two.value();
    }
    public void thisOwnGetter5() {
        this.own.n -= Two.value();
    }
    public void thisOwnGetter6() {
        this.own.n = Two.value();
    }
    public static void unqualifiedNumber0() {
        amount++;
    }
    public static void unqualifiedNumber1() {
        amount--;
    }
    public static void unqualifiedNumber2() {
        ++amount;
    }
    public static void unqualifiedNumber3() {
        --amount;
    }
    public static void unqualifiedNumber4() {
        amount += Two.value();
    }
    public static void unqualifiedNumber5() {
        amount -= Two.value();
    }
    public static void unqualifiedNumber6() {
        amount = Two.value();
    }
    public void unqualifiedOwnNumber0() {
        ownAmount++;
    }
    public void unqualifiedOwnNumber1() {
        ownAmount--;
    }
    public void unqualifiedOwnNumber2() {
        ++ownAmount;
    }
    public void unqualifiedOwnNumber3() {
        --ownAmount;
    }
    public void unqualifiedOwnNumber4() {
        ownAmount += Two.value();
    }
    public void unqualifiedOwnNumber5() {
        ownAmount -= Two.value();
    }
    public void unqualifiedOwnNumber6() {
        ownAmount = Two.value();
    }
    public void thisOwnNumber0() {
        this.ownAmount++;
    }
    public void thisOwnNumber1() {
        this.ownAmount--;
    }
    public void thisOwnNumber2() {
        ++this.ownAmount;
    }
    public void thisOwnNumber3() {
        --this.ownAmount;
    }
    public void thisOwnNumber4() {
        this.ownAmount += Two.value();
    }
    public void thisOwnNumber5() {
        this.ownAmount -= Two.value();
    }
    public void thisOwnNumber6() {
        this.ownAmount = Two.value();
    }
}
