@IsTest
private class FinT {
    static List<String> lines = new List<String>();
    static void line(String name) { lines.add(name + ': ' + FinRun.trail); FinRun.trail = ''; }
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void catchBodyFails() {
        try { FinRun.callInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('callInCatch');
        try { FinRun.throwInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('throwInCatch');
        try { FinRun.rethrowInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('rethrowInCatch');
        try { FinRun.wrapInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('wrapInCatch');
        try { FinRun.divideInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('divideInCatch');
        try { FinRun.nullInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('nullInCatch');
        try { FinRun.indexInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('indexInCatch');
        try { FinRun.convertInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('convertInCatch');
        try { FinRun.jsonInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('jsonInCatch');
        try { FinRun.dmlInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('dmlInCatch');
        try { FinRun.queryInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('queryInCatch');
        try { FinRun.constructorInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('constructorInCatch');
        try { FinRun.getterInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('getterInCatch');
        try { FinRun.deepInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('deepInCatch');
        try { FinRun.instanceInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('instanceInCatch');
        try { FinRun.castInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('castInCatch');
        try { FinRun.conditionInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('conditionInCatch');
        try { FinRun.argumentInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('argumentInCatch');
        try { FinRun.assignInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('assignInCatch');
        done();
    }
    @IsTest static void noCatch() {
        try { FinRun.tryCall(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('tryCall');
        try { FinRun.tryThrow(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('tryThrow');
        try { FinRun.tryDivide(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('tryDivide');
        try { FinRun.tryDml(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('tryDml');
        try { FinRun.tryQuery(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('tryQuery');
        try { FinRun.otherCatchCall(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('otherCatchCall');
        try { FinRun.otherCatchThrow(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('otherCatchThrow');
        try { FinRun.otherCatchDivide(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('otherCatchDivide');
        try { FinRun.otherCatchNull(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('otherCatchNull');
        try { FinRun.secondClause(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('secondClause');
        try { FinRun.secondClauseThrow(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('secondClauseThrow');
        try { FinRun.noFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('noFinally');
        done();
    }
    @IsTest static void nested() {
        try { FinRun.outerCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('outerCatch');
        try { FinRun.outerCatchFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('outerCatchFinally');
        try { FinRun.outerFinallyOnly(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('outerFinallyOnly');
        try { FinRun.nestedInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('nestedInCatch');
        try { FinRun.nestedInCatchHandled(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('nestedInCatchHandled');
        try { FinRun.nestedInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('nestedInFinally');
        try { FinRun.threeLevels(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('threeLevels');
        try { FinRun.acrossMethods(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('acrossMethods');
        done();
    }
    @IsTest static void finallyFails() {
        try { FinRun.finallyThrowsAfterGood(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyThrowsAfterGood');
        try { FinRun.finallyThrowsAfterTry(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyThrowsAfterTry');
        try { FinRun.finallyCallsAfterTry(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyCallsAfterTry');
        try { FinRun.finallyThrowsAfterCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyThrowsAfterCatch');
        try { FinRun.finallyThrowsAfterCallInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyThrowsAfterCallInCatch');
        try { FinRun.finallyThrowsAfterThrowInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyThrowsAfterThrowInCatch');
        try { FinRun.finallyCallsAfterCallInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyCallsAfterCallInCatch');
        try { FinRun.finallyDividesAfterCallInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyDividesAfterCallInCatch');
        try { FinRun.add('returned ' + FinRun.finallyFailsAfterReturn()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyFailsAfterReturn');
        try { FinRun.add('returned ' + FinRun.finallyFailsAfterReturnInCatch()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('finallyFailsAfterReturnInCatch');
        done();
    }
    @IsTest static void returns() {
        try { FinRun.add('returned ' + FinRun.returnInTry()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnInTry');
        try { FinRun.add('returned ' + FinRun.returnInCatch()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnInCatch');
        try { FinRun.add('returned ' + FinRun.returnChanged()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnChanged');
        try { FinRun.add('returned ' + FinRun.returnListChanged()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnListChanged');
        try { FinRun.add('returned ' + FinRun.returnFailsInTry()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnFailsInTry');
        try { FinRun.add('returned ' + FinRun.returnFailsInTryCaught()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnFailsInTryCaught');
        try { FinRun.add('returned ' + FinRun.returnFailsInCatch()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnFailsInCatch');
        try { FinRun.add('returned ' + FinRun.returnDividesInCatch()); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnDividesInCatch');
        try { FinRun.returnVoidInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('returnVoidInCatch');
        done();
    }
    @IsTest static void loops() {
        try { FinRun.breakInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('breakInCatch');
        try { FinRun.continueInCatch(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('continueInCatch');
        try { FinRun.breakInTry(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('breakInTry');
        try { FinRun.continueInWhile(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('continueInWhile');
        try { FinRun.callInCatchInLoop(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('callInCatchInLoop');
        try { FinRun.callInCatchForEach(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('callInCatchForEach');
        try { FinRun.loopOutside(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('loopOutside');
        done();
    }
    @IsTest static void effects() {
        try { FinRun.dmlInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('dmlInFinally');
        try { FinRun.dmlInFinallyAfterDmlFails(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('dmlInFinallyAfterDmlFails');
        try { FinRun.staticInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('staticInFinally');
        try { FinRun.localInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('localInFinally');
        try { FinRun.rollbackInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('rollbackInFinally');
        try { FinRun.queriesInFinally(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); } line('queriesInFinally');
        done();
    }
}
