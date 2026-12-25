public class OneRun {
    public static String trail = '';
    public static void add(String text) { trail += text + '; '; }
    public static String told(Exception e) { return e.getTypeName() + ' ' + e.getMessage(); }
    public static String take(OneSource given) { OneSource.called++; return 'taken'; }
    public static String two(OneSource a, OneSource b) { OneSource.called++; return 'two'; }
    public static String takeText(String given) { OneSource.called++; return 'taken'; }

    public static void call() { add(OneSource.shy.told()); }
    public static void field() { add(OneSource.shy.name); }
    public static void fieldSet() { OneSource.shy.name = 'x'; add('set'); }
    public static void safeCall() { add(OneSource.shy?.told()); }
    public static void safeField() { add(OneSource.shy?.name); }
    public static void partCall() { add(OneSource.shy.part.told()); }
    public static void argument() { add(take(OneSource.shy)); }
    public static void argumentCall() { add(takeText(OneSource.shy.told())); }
    public static void assign() { OneSource s = OneSource.shy; add('assigned'); }
    public static void concat() { add('a' + OneSource.shyText); }
    public static void textLength() { add('' + OneSource.shyText.length()); }
    public static void textChain() { add(OneSource.shyText.trim().toUpperCase()); }
    public static void parens() { add((OneSource.shy).told()); }
    public static void cast() { add(((OneSource) OneSource.shy).told()); }
    public static void method() { add(OneSource.getShy().told()); }
    public static void ternary() { add(OneSource.shy == null ? 'null' : 'other'); }
    public static void condition() { if (OneSource.shy != null) { add('other'); } }
    public static void plainStatement() { OneSource.shy.told(); add('went on'); }
    public static void typeTest() { Object o = OneSource.shy; add('' + (o instanceof OneSource)); }
    public static void debugged() { System.debug(OneSource.shy); add('went on'); }

    public static void listIndex() { add(OneSource.shyList[0]); }
    public static void listSize() { add('' + OneSource.shyList.size()); }
    public static void listAdd() { OneSource.shyList.add('x'); add('added'); }
    public static void listIndexCall() { add('' + OneSource.shyList[0].length()); }
    public static void listSet() { OneSource.shyList[0] = 'x'; add('set'); }
    public static void mapGet() { add(OneSource.shyMap.get('a')); }
    public static void mapPut() { OneSource.shyMap.put('b', 'x'); add('put'); }
    public static void recordField() { add(OneSource.shyAccount.Name); }
    public static void recordSet() { OneSource.shyAccount.Name = 'x'; add('set'); }
    public static void recordGet() { add('' + OneSource.shyAccount.get('Name')); }
    public static void bind() { add('' + [SELECT Id FROM Account WHERE Name = :OneSource.shyText].size()); }
    public static void bindField() { add('' + [SELECT Id FROM Account WHERE Name = :OneSource.shy.name].size()); }
    public static void bindCall() { add('' + [SELECT Id FROM Account WHERE Name = :OneSource.shy.told()].size()); }
    public static void bindList() { add('' + [SELECT Id FROM Account WHERE Name IN :OneSource.shyList].size()); }
    public static void forEach() { for (String s : OneSource.shyList) { add(s); } }
    public static void switched() { switch on OneSource.shyText { when 'text' { add('text'); } when else { add('else'); } } }
    public static void inConstructor() { add(new Account(Name = OneSource.shyText).Name); }
    public static void inNew() { add(new OneBox(OneSource.shy).kept.told()); }
    public static void inList() { add('' + new List<OneSource>{ OneSource.shy }.size()); }
    public static void increment() { OneSource.shyNumber++; add('' + OneSource.amount); }
    public static void addTo() { OneSource.shyNumber += 5; add('' + OneSource.amount); }
    public static void readNumber() { Integer n = OneSource.shyNumber + 1; add('' + n); }
    public static void setter() { OneSource.shySet = 'x'; add('set'); }

    public static void boomCall() { add(OneSource.boom.told()); }
    public static void boomField() { add(OneSource.boom.name); }
    public static void boomSafeCall() { add(OneSource.boom?.told()); }
    public static void boomSafeField() { add(OneSource.boom?.name); }
    public static void boomText() { add('' + OneSource.boomText.length()); }
    public static void boomArgument() { add(take(OneSource.boom)); }
    public static void boomBind() { add('' + [SELECT Id FROM Account WHERE Name = :OneSource.boomText].size()); }
    public static void boomPart() { add(OneSource.boom.part.told()); }
    public static void boomAssign() { OneSource s = OneSource.boom; }
    public static void boomFieldSet() { OneSource.boom.name = 'x'; }
    public static void boomGet() { add(OneSource.getBoom().told()); }
    public static void boomLoop() { for (Integer i = 0; i < 3; i++) { try { add(OneSource.boom.told()); } catch (Exception e) { add(e.getMessage()); } } }
    public static void shyLoop() { for (Integer i = 0; i < 3; i++) { try { add(OneSource.shy.told()); } catch (Exception e) { add(e.getMessage()); } } }

    public static void noneCall() { add(OneSource.none.told()); }
    public static void noneField() { add(OneSource.none.name); }
    public static void noneFieldSet() { OneSource.none.name = 'x'; }
    public static void nonePartCall() { add(OneSource.none.part.told()); }
    public static void noneSafeCall() { add('' + OneSource.none?.told()); }
    public static void noneSafeField() { add('' + OneSource.none?.name); }
    public static void noneSafePart() { add('' + OneSource.none?.part?.told()); }
    public static void noneSafePartCall() { add('' + OneSource.none?.part.told()); }
    public static void noneText() { add('' + OneSource.noneText.length()); }
    public static void noneList() { add('' + OneSource.noneList.size()); }
    public static void noneListIndex() { add('' + OneSource.noneList[0]); }
    public static void noneRecord() { add(OneSource.noneAccount.Name); }
    public static void noneThenSafe() { add('' + OneSource.noneText?.length()); }
    public static void noneMethod() { add(OneSource.getNone().told()); }

    public static void goodCall() { add(OneSource.good.told()); }
    public static void goodFails() { add(OneSource.good.fails()); }
    public static void goodShyMethod() { add(OneSource.good.shyMethod()); }
    public static void goodPart() { add(OneSource.good.part.told()); }
    public static void goodSelfFails() { add(OneSource.good.self().fails()); }
    public static void goodSelfShy() { add(OneSource.good.self().shyMethod()); }
    public static void goodSafeFails() { add(OneSource.good?.fails()); }
    public static void goodSafeShy() { add(OneSource.good?.shyMethod()); }
    public static void goodArgumentFails() { add(OneSource.good.takes(OneSource.shy)); }
    public static void goodArgumentBoom() { add(OneSource.good.takes(OneSource.boom)); }
    public static void goodArgumentText() { add(OneSource.good.withText(OneSource.getShyText())); }
    public static void goodVoidFails() { OneSource.good.voidFails(); }
    public static void goodText() { add(OneSource.goodText.substring(9)); }
    public static void goodListIndex() { add(OneSource.goodList[7]); }
    public static void goodRecordPut() { OneSource.goodAccount.put('NoSuchField__c', 'x'); }

    public static void variable() { OneSource o = new OneSource(); add(o.iShy.told()); }
    public static void variableField() { OneSource o = new OneSource(); add(o.iShy.name); }
    public static void variableSet() { OneSource o = new OneSource(); o.iShy.name = 'x'; add('set'); }
    public static void variableSafe() { OneSource o = new OneSource(); add(o.iShy?.told()); }
    public static void variableText() { OneSource o = new OneSource(); add('' + o.iShyText.length()); }
    public static void variableArgument() { OneSource o = new OneSource(); add(take(o.iShy)); }
    public static void variableBind() { OneSource o = new OneSource(); add('' + [SELECT Id FROM Account WHERE Name = :o.iShyText].size()); }
    public static void variablePart() { OneSource o = new OneSource(); add(o.iShy.part.told()); }
    public static void variableBoom() { OneSource o = new OneSource(); add(o.iBoom.told()); }
    public static void variableNone() { OneSource o = new OneSource(); add(o.iNone.told()); }
    public static void variableNoneSafe() { OneSource o = new OneSource(); add('' + o.iNone?.told()); }
    public static void variableNonePart() { OneSource o = new OneSource(); add(o.iNone.part.told()); }
    public static void variableFails() { OneSource o = new OneSource(); add(o.iGood.fails()); }
    public static void variableShyMethod() { OneSource o = new OneSource(); add(o.iGood.shyMethod()); }
    public static void thisCall() { add(new OneSource().thisCall()); }
    public static void bareCall() { add(new OneSource().bareCall()); }
    public static void thisField() { add(new OneSource().thisField()); }
    public static void bareStatic() { add(OneSource.bareStatic()); }
    public static void ownStatic() { add(OneSource.ownStatic()); }
    public static void bareText() { add(OneSource.bareText()); }
    public static void chained() { add(OneSource.good.iShy.told()); }
    public static void chainedField() { add(OneSource.good.iShy.name); }
    public static void chainedBoom() { add(OneSource.good.iBoom.told()); }
    public static void newChained() { add(new OneSource().iShy.told()); }
    public static void listOfThem() { List<OneSource> all = new List<OneSource>{ new OneSource() }; add(all[0].iShy.told()); }
    public static void subInstance() { OneSub o = new OneSub(); add(o.iShy.told()); }
    public static void innerClass() { OneSource.Part p = new OneSource.Part(); add(p.shyPart.told()); }

    public static void nullThenBoom() { add(OneSource.none.takes(OneSource.boom)); }
    public static void nullVariableThenBoom() { OneSource n; add(n.takes(OneSource.boom)); }
    public static void nullVariableThenShy() { OneSource n; add(n.takes(OneSource.good)); }
    public static void safeNullThenBoom() { add('' + OneSource.none?.takes(OneSource.boom)); }
    public static void nullFieldSet() { OneSource.none.name = OneSource.boomText; }
    public static void nullVariableFieldSet() { OneSource n; n.name = OneSource.boomText; }
    public static void leftThenRight() { add('' + (OneSource.goodText + OneSource.boomText)); }
    public static void bothBoom() { add(OneSource.boomText + OneSource.boomText); }
    public static void twoArguments() { add(two(OneSource.good, OneSource.boom)); }
    public static void twoArgumentsBoom() { add(two(OneSource.boom, OneSource.boom)); }
    public static void listThenIndex() { add(OneSource.goodList[OneSource.boomNumber]); }
    public static void listSetOrder() { OneSource.goodList[OneSource.goodNumber] = OneSource.boomText; }
    public static void nullListIndex() { add(OneSource.noneList[OneSource.boomNumber]); }
    public static void goodChain() { add(OneSource.good.takes(OneSource.good.self())); }
    public static void goodThenBoomText() { add('' + OneSource.goodText.indexOf(OneSource.boomText)); }
    public static void goodListAdd() { OneSource.goodList.add(OneSource.boomText); }
    public static void nullListAdd() { OneSource.noneList.add(OneSource.boomText); }

    public static void noneRecordVariable() { Account a = OneSource.noneAccount; add('' + a.Name); }
    public static void noneRecordGet() { add('' + OneSource.noneAccount.get('Name')); }
    public static void noneRecordId() { add('' + OneSource.noneAccount.Id); }
    public static void noneRecordParent() { add('' + OneSource.noneAccount.Owner.Name); }
    public static void noneRecordSafe() { add('' + OneSource.noneAccount?.Name); }
    public static void noneRecordSet() { OneSource.noneAccount.Name = 'x'; add('set'); }
    public static void noneRecordMethod() { add('' + OneSource.getNoneAccount().Name); }
    public static void noneRecordInstance() { add('' + new OneSource().iNoneAccount.Name); }
    public static void noneRecordInstanceVariable() { OneSource o = new OneSource(); add('' + o.iNoneAccount.Name); }
    public static void noneRecordCompare() { add('' + (OneSource.noneAccount.Name == null)); }
    public static void noneRecordConcat() { add(OneSource.noneAccount.Name + 'x'); }
    public static void noneRecordStored() { add('' + OneSource.storedAccount.Name); }
    public static void noneRecordStoredField() { add('' + OneSource.fieldAccount.Name); }
    public static void shyRecord() { add(OneSource.shyAccount.Owner.Name); }
    public static void mapRecord() { add('' + new Map<String, Account>().get('a').Name); }
    public static void mapObject() { add('' + new Map<String, OneSource>().get('a').name); }

    public static void instanceField() { OneSource o = new OneSource(); add('' + o.nullAccount.Name); }
    public static void instanceAuto() { OneSource o = new OneSource(); add('' + o.autoAccount.Name); }
    public static void instanceFieldGet() { OneSource o = new OneSource(); add('' + o.nullAccount.get('Name')); }
    public static void instanceFieldId() { OneSource o = new OneSource(); add('' + o.nullAccount.Id); }
    public static void instanceFieldNumber() { OneSource o = new OneSource(); add('' + o.nullAccount.AnnualRevenue); }
    public static void instanceFieldLength() { OneSource o = new OneSource(); add('' + o.nullAccount.Name.length()); }
    public static void instanceFieldParent() { OneSource o = new OneSource(); add('' + o.nullAccount.Owner.Name); }
    public static void instanceFieldSet() { OneSource o = new OneSource(); o.nullAccount.Name = 'x'; add('set'); }
    public static void instanceFieldCompare() { OneSource o = new OneSource(); add('' + (o.nullAccount.Name == null)); }
    public static void instanceFieldMethod() { OneSource o = new OneSource(); add('' + o.nullAccount.getSObjectType()); }
    public static void instanceMethod() { OneSource o = new OneSource(); add('' + o.getOwnAccount().Name); }
    public static void instanceFieldAssign() { OneSource o = new OneSource(); String s = o.nullAccount.Name; add('' + s); }
    public static void instanceThis() { OneSource o = new OneSource(); add('' + o.thisRecord()); }
    public static void instanceBare() { OneSource o = new OneSource(); add('' + o.bareRecord()); }
    public static void instancePart() { OneSource o = new OneSource(); o.part = new OneSource(); add('' + o.part.nullAccount.Name); }
    public static void instanceNullPart() { OneSource o = new OneSource(); add('' + o.part.nullAccount.Name); }
    public static void instanceList() { OneSource o = new OneSource(); List<OneSource> all = new List<OneSource>{ o }; add('' + all[0].nullAccount.Name); }
    public static void instanceBind() { OneSource o = new OneSource(); add('' + [SELECT Id FROM Account WHERE Name = :o.nullAccount.Name].size()); }
    public static void instanceGetterSet() { OneSource o = new OneSource(); o.iNoneAccount.Name = 'x'; add('set'); }
    public static void staticOfOwn() { OneSource o = new OneSource(); add('' + OneSource.bareStaticRecord()); }
    public static void wrapperOfRecord() { OneSource o = new OneSource(); add('' + new OneBox(null).record.Name); }
    public static void instanceOwnType() { OneSource o = new OneSource(); add('' + o.part.name); }

    public static void lazyFirst() { add(OneLazy.one.told()); add('made ' + OneLazy.made); }
    public static void lazyAgain() { add(OneLazy.one.told()); add('made ' + OneLazy.made); }
    public static void lazySafe() { OneLazy.reset(); add(OneLazy.one?.told()); add('made ' + OneLazy.made); }
    public static void lazyField() { OneLazy.reset(); add(OneLazy.one.name); add('made ' + OneLazy.made); }
}
