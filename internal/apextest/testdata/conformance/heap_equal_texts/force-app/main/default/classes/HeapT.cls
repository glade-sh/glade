@IsTest
private class HeapT {
    static List<String> lines = new List<String>();
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void inClass1() {
        HeapRun.first();
        lines.add('repeatTwice: same ' + HeapRun.repeatTwiceSame() + ' other ' + HeapRun.repeatTwiceOther());
        lines.add('concatTwice: same ' + HeapRun.concatTwiceSame() + ' other ' + HeapRun.concatTwiceOther());
        lines.add('literalAndComputed: same ' + HeapRun.literalAndComputedSame() + ' other ' + HeapRun.literalAndComputedOther());
        lines.add('literalTwice: same ' + HeapRun.literalTwiceSame() + ' other ' + HeapRun.literalTwiceOther());
        lines.add('oneTextTwoVariables: same ' + HeapRun.oneTextTwoVariablesSame() + ' other ' + HeapRun.oneTextTwoVariablesOther());
        lines.add('escapeTwice: same ' + HeapRun.escapeTwiceSame() + ' other ' + HeapRun.escapeTwiceOther());
        lines.add('lineBreakTwice: same ' + HeapRun.lineBreakTwiceSame() + ' other ' + HeapRun.lineBreakTwiceOther());
        done();
    }
    @IsTest static void inClass2() {
        HeapRun.first();
        lines.add('literalFieldAfter: same ' + HeapRun.literalFieldAfterSame() + ' other ' + HeapRun.literalFieldAfterOther());
        lines.add('literalFieldBefore: same ' + HeapRun.literalFieldBeforeSame() + ' other ' + HeapRun.literalFieldBeforeOther());
        lines.add('variableInField: same ' + HeapRun.variableInFieldSame() + ' other ' + HeapRun.variableInFieldOther());
        lines.add('twoRecords: same ' + HeapRun.twoRecordsSame() + ' other ' + HeapRun.twoRecordsOther());
        lines.add('variableAndTwoRecords: same ' + HeapRun.variableAndTwoRecordsSame() + ' other ' + HeapRun.variableAndTwoRecordsOther());
        lines.add('computedVariableInTwoRecords: same ' + HeapRun.computedVariableInTwoRecordsSame() + ' other ' + HeapRun.computedVariableInTwoRecordsOther());
        lines.add('joinedLiterals: same ' + HeapRun.joinedLiteralsSame() + ' other ' + HeapRun.joinedLiteralsOther());
        done();
    }
    @IsTest static void inClass3() {
        HeapRun.first();
        lines.add('computedInField: same ' + HeapRun.computedInFieldSame() + ' other ' + HeapRun.computedInFieldOther());
        lines.add('listOfLiterals: same ' + HeapRun.listOfLiteralsSame() + ' other ' + HeapRun.listOfLiteralsOther());
        lines.add('listOfComputed: same ' + HeapRun.listOfComputedSame() + ' other ' + HeapRun.listOfComputedOther());
        lines.add('mapKeys: same ' + HeapRun.mapKeysSame() + ' other ' + HeapRun.mapKeysOther());
        lines.add('toUpper: same ' + HeapRun.toUpperSame() + ' other ' + HeapRun.toUpperOther());
        lines.add('substrings: same ' + HeapRun.substringsSame() + ' other ' + HeapRun.substringsOther());
        lines.add('deserialized: same ' + HeapRun.deserializedSame() + ' other ' + HeapRun.deserializedOther());
        done();
    }
    @IsTest static void inClass4() {
        HeapRun.first();
        lines.add('queriedAndLiteral: same ' + HeapRun.queriedAndLiteralSame() + ' other ' + HeapRun.queriedAndLiteralOther());
        lines.add('queriedTwoRows: same ' + HeapRun.queriedTwoRowsSame() + ' other ' + HeapRun.queriedTwoRowsOther());
        done();
    }
    @IsTest static void twoMethods() {
        Integer z0 = Limits.getHeapSize(); String a = HeapRun.one(); Integer z1 = Limits.getHeapSize(); String b = HeapRun.two(); Integer z2 = Limits.getHeapSize(); String c = HeapRun.three(); Integer z3 = Limits.getHeapSize(); String d = HeapRun.one(); Integer z4 = Limits.getHeapSize();
        lines.add('first: ' + (z1 - z0)); lines.add('second method, same text: ' + (z2 - z1)); lines.add('third method, other text: ' + (z3 - z2)); lines.add('first method again: ' + (z4 - z3)); lines.add('held: ' + (a + b + c + d).length()); done();
    }
    @IsTest static void computedTwice() {
        Integer z0 = Limits.getHeapSize(); String a = HeapRun.computed(); Integer z1 = Limits.getHeapSize(); String b = HeapRun.computed(); Integer z2 = Limits.getHeapSize();
        lines.add('first: ' + (z1 - z0)); lines.add('second: ' + (z2 - z1)); lines.add('held: ' + (a + b).length()); done();
    }
    @IsTest static void twoClasses() {
        HeapOne.clear(); HeapTwo.clear();
        Integer z0 = Limits.getHeapSize(); HeapOne.fill(); Integer z1 = Limits.getHeapSize(); HeapTwo.fill(); Integer z2 = Limits.getHeapSize(); HeapTwo.other(); Integer z3 = Limits.getHeapSize();
        lines.add('one class: ' + (z1 - z0)); lines.add('the other, same text: ' + (z2 - z1)); lines.add('other text instead: ' + (z3 - z2)); done();
    }
    @IsTest static void staticAndField() {
        HeapOne.clear(); HeapOne.fill();
        Integer z0 = Limits.getHeapSize(); Account a = new Account(Name = 'same text of forty characters, number one'); Integer z1 = Limits.getHeapSize(); Account b = new Account(Name = 'same text of forty characters, number two'); Integer z2 = Limits.getHeapSize(); Account c = new Account(Name = HeapOne.text); Integer z3 = Limits.getHeapSize();
        lines.add('same text: ' + (z1 - z0)); lines.add('other text: ' + (z2 - z1)); lines.add('the static itself: ' + (z3 - z2)); lines.add('held: ' + (a.Name + b.Name + c.Name).length()); done();
    }
    @IsTest static void loops() {
        HeapRun.loops('null', 1);
        for (String kind : new List<String>{ 'escaped', 'plain', 'computed', 'number', 'null' }) { lines.add(kind + ': 1 pass ' + HeapRun.loops(kind, 1) + ', 20 passes ' + HeapRun.loops(kind, 20) + ', 40 passes ' + HeapRun.loops(kind, 40)); }
        done();
    }
    @IsTest static void loopEscaped1() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 1; i++) { out.add('it\'s one literal of forty characters, 1'); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
    @IsTest static void loopEscaped20() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 20; i++) { out.add('it\'s one literal of forty characters, 1'); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
    @IsTest static void loopPlain1() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 1; i++) { out.add('same text of forty characters, number one'); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
    @IsTest static void loopPlain20() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 20; i++) { out.add('same text of forty characters, number one'); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
    @IsTest static void loopComputed1() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 1; i++) { out.add('ab'.repeat(20)); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
    @IsTest static void loopComputed20() { Integer before = Limits.getHeapSize(); List<String> out = new List<String>(); for (Integer i = 0; i < 20; i++) { out.add('ab'.repeat(20)); } Integer after = Limits.getHeapSize(); System.assert(false, 'ROWS\nloop: ' + (after - before) + ' held ' + out.size()); }
}
