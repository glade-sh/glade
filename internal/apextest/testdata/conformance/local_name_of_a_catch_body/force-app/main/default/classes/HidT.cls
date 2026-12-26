@IsTest
private class HidT {
    @IsTest
    static void afterwards() {
        Hid.afterwards();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void noException() {
        Hid.noException();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void bodyFails() {
        Hid.bodyFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void bodyThrows() {
        Hid.bodyThrows();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void bodyThrowsNoFinally() {
        Hid.bodyThrowsNoFinally();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void number() {
        Hid.number();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void written() {
        Hid.written();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void writtenAfter() {
        Hid.writtenAfter();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void writtenInTheBody() {
        Hid.writtenInTheBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void staticProperty() {
        Hid.staticProperty();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void qualified() {
        Hid.qualified();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void newLocalAfter() {
        Hid.newLocalAfter();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void localInFinally() {
        Hid.localInFinally();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void inBothBodies() {
        Hid.inBothBodies();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void twoStatements() {
        Hid.twoStatements();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void nestedCatch() {
        Hid.nestedCatch();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void inALoop() {
        Hid.inALoop();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void continued() {
        Hid.continued();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void broken() {
        Hid.broken();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void nameOfTheException() {
        Hid.nameOfTheException();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void calledMethod() {
        Hid.calledMethod();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void returnInTheBody() {
        Hid.returnInTheBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void tryBody() {
        Hid.tryBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void ifBlock() {
        Hid.ifBlock();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void ifBlockFails() {
        Hid.ifBlockFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void ifBlockInTheBody() {
        Hid.ifBlockInTheBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void plainBlock() {
        Hid.plainBlock();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forVariable() {
        Hid.forVariable();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forEachVariable() {
        Hid.forEachVariable();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forBody() {
        Hid.forBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void whileBody() {
        Hid.whileBody();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void switchBlock() {
        Hid.switchBlock();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void switchBlockFails() {
        Hid.switchBlockFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void loopBodyFails() {
        Hid.loopBodyFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void secondCatch() {
        Hid.secondCatch();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void parameter() {
        Hid.parameter();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void parameterInAFailingMethod() {
        Hid.parameterInAFailingMethod();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void finallyBodyFails() {
        Hid.finallyBodyFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void whileBodyFails() {
        Hid.whileBodyFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void doBodyFails() {
        Hid.doBodyFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void doCondition() {
        Hid.doCondition();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forVariableFails() {
        Hid.forVariableFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forEachVariableFails() {
        Hid.forEachVariableFails();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void forEachBreak() {
        Hid.forEachBreak();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void switchElse() {
        Hid.switchElse();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void switchRecordVariable() {
        Hid.switchRecordVariable();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void numberInAllBlocks() {
        Hid.numberInAllBlocks();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void bodyThrowsNumber() {
        Hid.bodyThrowsNumber();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void field() {
        Hid h = new Hid();
        h.field();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void fieldAfter() {
        Hid h = new Hid();
        h.fieldAfter();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void fieldBodyThrows() {
        Hid h = new Hid();
        h.fieldBodyThrows();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void ownProperty() {
        Hid h = new Hid();
        h.ownProperty();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void fieldList() {
        Hid h = new Hid();
        h.fieldList();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void staticFromInstance() {
        Hid h = new Hid();
        h.staticFromInstance();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void ofTheOuterClass() {
        new Hid.Within().ofTheOuterClass();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept());
    }
    @IsTest
    static void inherited() {
        HidSub h = new HidSub();
        h.inherited();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
    @IsTest
    static void inheritedStatic() {
        HidSub h = new HidSub();
        h.inheritedStatic();
        System.assert(false, 'ROWS\nresult: ' + Hid.trail + Hid.kept() + h.ownKept());
    }
}
