@IsTest
private class ViewAliasTest {
    private static String wishAnswer() {
        String before = ViewOver.which(ViewHolder.kept);
        ViewBase alias = ViewHolder.kept;
        alias.touch();
        String after = ViewOver.which(ViewHolder.kept);
        return 'before=' + before + ';after=' + after;
    }
    @IsTest static void wish() {
        String got;
        try { got = wishAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String wishTwoOverloadsAnswer() {
        String before = ViewPair.which(ViewHolder.kept);
        ViewBase alias = ViewHolder.kept;
        alias.touch();
        return 'before=' + before + ';after=' + ViewPair.which(ViewHolder.kept) + ';alias=' + ViewPair.which(alias);
    }
    @IsTest static void wishTwoOverloads() {
        String got;
        try { got = wishTwoOverloadsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String byParameterAnswer() {
        ViewHolder.grow(ViewHolder.kept);
        return 'after=' + ViewOver.which(ViewHolder.kept) + ';count=' + ViewHolder.kept.n;
    }
    @IsTest static void byParameter() {
        String got;
        try { got = byParameterAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String byInterfaceAnswer() {
        ViewFace alias = ViewHolder.kept;
        alias.touch();
        return 'after=' + ViewOver.which(ViewHolder.kept) + ';alias=' + ViewOver.which(alias);
    }
    @IsTest static void byInterface() {
        String got;
        try { got = byInterfaceAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String byObjectAnswer() {
        Object alias = ViewHolder.kept;
        ((ViewBase) alias).touch();
        return 'after=' + ViewOver.which(ViewHolder.kept) + ';alias=' + ViewOver.which(alias) + ';cast=' + ViewOver.which((ViewBase) alias);
    }
    @IsTest static void byObject() {
        String got;
        try { got = byObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String propertyStaticAnswer() {
        ViewHolder.prop = new ViewSub();
        ViewBase alias = ViewHolder.prop;
        alias.touch();
        return 'after=' + ViewOver.which(ViewHolder.prop);
    }
    @IsTest static void propertyStatic() {
        String got;
        try { got = propertyStaticAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String fieldAnswer() {
        ViewHolder h = new ViewHolder();
        ViewBase alias = h.held;
        alias.touch();
        return 'after=' + ViewOver.which(h.held);
    }
    @IsTest static void field() {
        String got;
        try { got = fieldAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String localAliasAnswer() {
        ViewSub own = new ViewSub();
        ViewBase alias = own;
        alias.touch();
        return 'after=' + ViewOver.which(own) + ';alias=' + ViewOver.which(alias);
    }
    @IsTest static void localAlias() {
        String got;
        try { got = localAliasAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String elementAnswer() {
        ViewBase alias = ViewHolder.rows[0];
        alias.touch();
        return 'after=' + ViewOver.which(ViewHolder.rows[0]);
    }
    @IsTest static void element() {
        String got;
        try { got = elementAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String wideStaticsAnswer() {
        ViewSub narrow = (ViewSub) ViewHolder.wide;
        narrow.touch();
        ViewSub second = (ViewSub) ViewHolder.face;
        second.touch();
        ViewSub third = (ViewSub) ViewHolder.thing;
        third.touch();
        return 'wide=' + ViewOver.which(ViewHolder.wide) + ';face=' + ViewOver.which(ViewHolder.face) + ';object=' + ViewOver.which(ViewHolder.thing);
    }
    @IsTest static void wideStatics() {
        String got;
        try { got = wideStaticsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String assignedFromWideAnswer() {
        ViewBase wide = new ViewSub();
        ViewHolder.kept = (ViewSub) wide;
        ViewHolder.wide = ViewHolder.kept;
        return 'kept=' + ViewOver.which(ViewHolder.kept) + ';wide=' + ViewOver.which(ViewHolder.wide);
    }
    @IsTest static void assignedFromWide() {
        String got;
        try { got = assignedFromWideAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String listOfClassAnswer() {
        List<ViewBase> alias = ViewHolder.rows;
        alias.add(new ViewSub());
        ViewHolder.growRows(ViewHolder.rows);
        return 'after=' + ViewOver.rows(ViewHolder.rows) + ';alias=' + ViewOver.rows(alias) + ';size=' + ViewHolder.rows.size();
    }
    @IsTest static void listOfClass() {
        String got;
        try { got = listOfClassAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String listOfRecordsAnswer() {
        List<SObject> alias = ViewHolder.accounts;
        alias.add(new Account());
        return 'after=' + ViewOver.records(ViewHolder.accounts) + ';alias=' + ViewOver.records(alias) + ';size=' + ViewHolder.accounts.size();
    }
    @IsTest static void listOfRecords() {
        String got;
        try { got = listOfRecordsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordStaticAnswer() {
        SObject alias = ViewHolder.account;
        alias.put('Name', 'x');
        return 'after=' + ViewOver.record(ViewHolder.account) + ';alias=' + ViewOver.record(alias);
    }
    @IsTest static void recordStatic() {
        String got;
        try { got = recordStaticAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
