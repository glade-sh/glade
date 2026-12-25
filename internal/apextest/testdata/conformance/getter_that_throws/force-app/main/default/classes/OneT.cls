@IsTest
private class OneT {
    static List<String> lines = new List<String>();
    static void line(String name) { lines.add(name + ': ' + OneRun.trail + 'asked ' + OneSource.asked + ' called ' + OneSource.called); OneRun.trail = ''; OneSource.asked = 0; OneSource.called = 0; OneSource.amount = 1; }
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void staticShy() {
        try { OneRun.call(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('call');
        try { OneRun.field(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('field');
        try { OneRun.fieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('fieldSet');
        try { OneRun.safeCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('safeCall');
        try { OneRun.safeField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('safeField');
        try { OneRun.partCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('partCall');
        try { OneRun.argument(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('argument');
        try { OneRun.argumentCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('argumentCall');
        try { OneRun.assign(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('assign');
        try { OneRun.concat(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('concat');
        try { OneRun.textLength(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('textLength');
        try { OneRun.textChain(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('textChain');
        try { OneRun.parens(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('parens');
        try { OneRun.cast(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('cast');
        try { OneRun.method(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('method');
        try { OneRun.ternary(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('ternary');
        try { OneRun.condition(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('condition');
        try { OneRun.plainStatement(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('plainStatement');
        try { OneRun.typeTest(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('typeTest');
        try { OneRun.debugged(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('debugged');
        done();
    }
    @IsTest static void staticShyValues() {
        try { OneRun.listIndex(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listIndex');
        try { OneRun.listSize(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listSize');
        try { OneRun.listAdd(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listAdd');
        try { OneRun.listIndexCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listIndexCall');
        try { OneRun.listSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listSet');
        try { OneRun.mapGet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('mapGet');
        try { OneRun.mapPut(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('mapPut');
        try { OneRun.recordField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('recordField');
        try { OneRun.recordSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('recordSet');
        try { OneRun.recordGet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('recordGet');
        try { OneRun.bind(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bind');
        try { OneRun.bindField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bindField');
        try { OneRun.bindCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bindCall');
        try { OneRun.bindList(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bindList');
        try { OneRun.forEach(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('forEach');
        try { OneRun.switched(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('switched');
        try { OneRun.inConstructor(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('inConstructor');
        try { OneRun.inNew(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('inNew');
        try { OneRun.inList(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('inList');
        try { OneRun.increment(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('increment');
        try { OneRun.addTo(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('addTo');
        try { OneRun.readNumber(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('readNumber');
        try { OneRun.setter(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('setter');
        done();
    }
    @IsTest static void staticBoom() {
        try { OneRun.boomCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomCall');
        try { OneRun.boomField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomField');
        try { OneRun.boomSafeCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomSafeCall');
        try { OneRun.boomSafeField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomSafeField');
        try { OneRun.boomText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomText');
        try { OneRun.boomArgument(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomArgument');
        try { OneRun.boomBind(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomBind');
        try { OneRun.boomPart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomPart');
        try { OneRun.boomAssign(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomAssign');
        try { OneRun.boomFieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomFieldSet');
        try { OneRun.boomGet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomGet');
        try { OneRun.boomLoop(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('boomLoop');
        try { OneRun.shyLoop(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('shyLoop');
        done();
    }
    @IsTest static void staticNone() {
        try { OneRun.noneCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneCall');
        try { OneRun.noneField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneField');
        try { OneRun.noneFieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneFieldSet');
        try { OneRun.nonePartCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nonePartCall');
        try { OneRun.noneSafeCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneSafeCall');
        try { OneRun.noneSafeField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneSafeField');
        try { OneRun.noneSafePart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneSafePart');
        try { OneRun.noneSafePartCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneSafePartCall');
        try { OneRun.noneText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneText');
        try { OneRun.noneList(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneList');
        try { OneRun.noneListIndex(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneListIndex');
        try { OneRun.noneRecord(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecord');
        try { OneRun.noneThenSafe(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneThenSafe');
        try { OneRun.noneMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneMethod');
        done();
    }
    @IsTest static void receiverGood() {
        try { OneRun.goodCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodCall');
        try { OneRun.goodFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodFails');
        try { OneRun.goodShyMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodShyMethod');
        try { OneRun.goodPart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodPart');
        try { OneRun.goodSelfFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodSelfFails');
        try { OneRun.goodSelfShy(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodSelfShy');
        try { OneRun.goodSafeFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodSafeFails');
        try { OneRun.goodSafeShy(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodSafeShy');
        try { OneRun.goodArgumentFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodArgumentFails');
        try { OneRun.goodArgumentBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodArgumentBoom');
        try { OneRun.goodArgumentText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodArgumentText');
        try { OneRun.goodVoidFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodVoidFails');
        try { OneRun.goodText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodText');
        try { OneRun.goodListIndex(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodListIndex');
        try { OneRun.goodRecordPut(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodRecordPut');
        done();
    }
    @IsTest static void instance() {
        try { OneRun.variable(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variable');
        try { OneRun.variableField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableField');
        try { OneRun.variableSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableSet');
        try { OneRun.variableSafe(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableSafe');
        try { OneRun.variableText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableText');
        try { OneRun.variableArgument(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableArgument');
        try { OneRun.variableBind(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableBind');
        try { OneRun.variablePart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variablePart');
        try { OneRun.variableBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableBoom');
        try { OneRun.variableNone(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableNone');
        try { OneRun.variableNoneSafe(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableNoneSafe');
        try { OneRun.variableNonePart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableNonePart');
        try { OneRun.variableFails(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableFails');
        try { OneRun.variableShyMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('variableShyMethod');
        try { OneRun.thisCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('thisCall');
        try { OneRun.bareCall(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bareCall');
        try { OneRun.thisField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('thisField');
        try { OneRun.bareStatic(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bareStatic');
        try { OneRun.ownStatic(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('ownStatic');
        try { OneRun.bareText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bareText');
        try { OneRun.chained(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('chained');
        try { OneRun.chainedField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('chainedField');
        try { OneRun.chainedBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('chainedBoom');
        try { OneRun.newChained(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('newChained');
        try { OneRun.listOfThem(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listOfThem');
        try { OneRun.subInstance(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('subInstance');
        try { OneRun.innerClass(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('innerClass');
        done();
    }
    @IsTest static void order() {
        try { OneRun.nullThenBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullThenBoom');
        try { OneRun.nullVariableThenBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullVariableThenBoom');
        try { OneRun.nullVariableThenShy(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullVariableThenShy');
        try { OneRun.safeNullThenBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('safeNullThenBoom');
        try { OneRun.nullFieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullFieldSet');
        try { OneRun.nullVariableFieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullVariableFieldSet');
        try { OneRun.leftThenRight(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('leftThenRight');
        try { OneRun.bothBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('bothBoom');
        try { OneRun.twoArguments(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('twoArguments');
        try { OneRun.twoArgumentsBoom(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('twoArgumentsBoom');
        try { OneRun.listThenIndex(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listThenIndex');
        try { OneRun.listSetOrder(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('listSetOrder');
        try { OneRun.nullListIndex(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullListIndex');
        try { OneRun.goodChain(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodChain');
        try { OneRun.goodThenBoomText(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodThenBoomText');
        try { OneRun.goodListAdd(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('goodListAdd');
        try { OneRun.nullListAdd(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('nullListAdd');
        done();
    }
    @IsTest static void nullRecords() {
        try { OneRun.noneRecordVariable(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordVariable');
        try { OneRun.noneRecordGet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordGet');
        try { OneRun.noneRecordId(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordId');
        try { OneRun.noneRecordParent(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordParent');
        try { OneRun.noneRecordSafe(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordSafe');
        try { OneRun.noneRecordSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordSet');
        try { OneRun.noneRecordMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordMethod');
        try { OneRun.noneRecordInstance(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordInstance');
        try { OneRun.noneRecordInstanceVariable(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordInstanceVariable');
        try { OneRun.noneRecordCompare(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordCompare');
        try { OneRun.noneRecordConcat(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordConcat');
        try { OneRun.noneRecordStored(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordStored');
        try { OneRun.noneRecordStoredField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('noneRecordStoredField');
        try { OneRun.shyRecord(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('shyRecord');
        try { OneRun.mapRecord(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('mapRecord');
        try { OneRun.mapObject(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('mapObject');
        done();
    }
    @IsTest static void nullRecordsInInstance() {
        try { OneRun.instanceField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceField');
        try { OneRun.instanceAuto(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceAuto');
        try { OneRun.instanceFieldGet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldGet');
        try { OneRun.instanceFieldId(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldId');
        try { OneRun.instanceFieldNumber(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldNumber');
        try { OneRun.instanceFieldLength(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldLength');
        try { OneRun.instanceFieldParent(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldParent');
        try { OneRun.instanceFieldSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldSet');
        try { OneRun.instanceFieldCompare(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldCompare');
        try { OneRun.instanceFieldMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldMethod');
        try { OneRun.instanceMethod(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceMethod');
        try { OneRun.instanceFieldAssign(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceFieldAssign');
        try { OneRun.instanceThis(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceThis');
        try { OneRun.instanceBare(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceBare');
        try { OneRun.instancePart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instancePart');
        try { OneRun.instanceNullPart(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceNullPart');
        try { OneRun.instanceList(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceList');
        try { OneRun.instanceBind(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceBind');
        try { OneRun.instanceGetterSet(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceGetterSet');
        try { OneRun.staticOfOwn(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('staticOfOwn');
        try { OneRun.wrapperOfRecord(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('wrapperOfRecord');
        try { OneRun.instanceOwnType(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('instanceOwnType');
        done();
    }
    @IsTest static void constructors() {
        try { OneRun.lazyFirst(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('lazyFirst');
        try { OneRun.lazyAgain(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('lazyAgain');
        try { OneRun.lazySafe(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('lazySafe');
        try { OneRun.lazyField(); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } line('lazyField');
        done();
    }
    static void single(String name) { lines.add(name + ': ' + OneRun.trail + 'made ' + OneSingle.made + ' asked ' + OneSingle.asked); OneRun.trail = ''; }
    @IsTest static void single() {
        for (Integer i = 0; i < 3; i++) { try { OneRun.add(OneSingle.one.told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } single('single' + i); }
        try { OneRun.add(OneSingle.none.told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } single('singleNone');
        try { OneRun.add(OneSingle.none.part.told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } single('singleNonePart');
        done();
    }
    @IsTest static void initializer() {
        for (Integer i = 0; i < 2; i++) { try { OneRun.add(OneInit.kept.told()); } catch (Exception e) { OneRun.add('out ' + OneRun.told(e)); } lines.add('initializer' + i + ': ' + OneRun.trail + 'asked ' + OneSource.asked); OneRun.trail = ''; }
        done();
    }
}
