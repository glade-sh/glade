@IsTest
private class OvSetTest {
    private static String overriddenAnswer() {
        return 'viaThis=' + new OvSub().viaThis() + ';plain=' + new OvSub().plain() + ';outside=' + new OvSub().told('x');
    }
    @IsTest static void overridden() {
        String got;
        try { got = overriddenAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String overriddenByBaseAnswer() {
        OvBase b = new OvSub();
        return 'text=' + b.told('x');
    }
    @IsTest static void overriddenByBase() {
        String got;
        try { got = overriddenByBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String overriddenSuperAnswer() {
        return 'text=' + new OvSub().viaSuper() + ';object=' + new OvSub().viaSuperObject();
    }
    @IsTest static void overriddenSuper() {
        String got;
        try { got = overriddenSuperAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String overriddenObjectAnswer() {
        Object x = 'x';
        OvBase b = new OvSub();
        return 'viaThis=' + new OvSub().viaThisObject() + ';plain=' + new OvSub().plainObject() + ';outside=' + new OvSub().told(x) + ';byBase=' + b.told(x);
    }
    @IsTest static void overriddenObject() {
        String got;
        try { got = overriddenObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String overriddenOtherOrderAnswer() {
        OvSubFirstBase b = new OvSubFirst();
        return 'viaThis=' + new OvSubFirst().viaThis() + ';plain=' + new OvSubFirst().plain() + ';outside=' + new OvSubFirst().told('x') + ';byBase=' + b.told('x');
    }
    @IsTest static void overriddenOtherOrder() {
        String got;
        try { got = overriddenOtherOrderAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String separateAnswer() {
        return 'viaThis=' + new OvPlainSub().viaThis() + ';plain=' + new OvPlainSub().plain() + ';outside=' + new OvPlainSub().told('x');
    }
    @IsTest static void separate() {
        String got;
        try { got = separateAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String separateObjectAnswer() {
        Object x = 'x';
        return 'viaThis=' + new OvPlainSub().viaThisObject() + ';outside=' + new OvPlainSub().told(x);
    }
    @IsTest static void separateObject() {
        String got;
        try { got = separateObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String separateByBaseAnswer() {
        OvPlainBase b = new OvPlainSub();
        return 'text=' + b.told('x');
    }
    @IsTest static void separateByBase() {
        String got;
        try { got = separateByBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String narrowInSubAnswer() {
        Object x = 'x';
        OvWideBase b = new OvNarrowSub();
        return 'viaThis=' + new OvNarrowSub().viaThis(x) + ';plain=' + new OvNarrowSub().plain(x) + ';outside=' + new OvNarrowSub().told(x) + ';textOutside=' + new OvNarrowSub().told('x') + ';textViaThis=' + new OvNarrowSub().viaThisText() + ';byBase=' + b.told('x');
    }
    @IsTest static void narrowInSub() {
        String got;
        try { got = narrowInSubAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String threeLevelsAnswer() {
        OvThreeMiddle m = new OvThreeLow();
        return 'low=' + new OvThreeLow().told('x') + ';viaThis=' + new OvThreeLow().viaThis() + ';byMiddle=' + m.told('x') + ';lowInteger=' + new OvThreeLow().told(1) + ';middleInteger=' + m.told(1) + ';far=' + new OvThreeFarLow().told('x');
    }
    @IsTest static void threeLevels() {
        String got;
        try { got = threeLevelsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String protectedBaseAnswer() {
        return 'viaThis=' + new OvProSub().viaThis() + ';plain=' + new OvProSub().plain();
    }
    @IsTest static void protectedBase() {
        String got;
        try { got = protectedBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String privateBaseAnswer() {
        Object x = 'x';
        OvPriBase b = new OvPriText();
        return 'viaThisObject=' + new OvPriSub().viaThisObject() + ';object=' + new OvPriSub().told(x) + ';own=' + new OvPriSub().own() + ';ownOfText=' + b.own() + ';text=' + new OvPriText().viaThis() + ';textOutside=' + new OvPriText().told('x');
    }
    @IsTest static void privateBase() {
        String got;
        try { got = privateBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String abstractBaseAnswer() {
        OvAbsBase b = new OvAbsSub();
        return 'viaThis=' + new OvAbsSub().viaThis() + ';outside=' + new OvAbsSub().told('x') + ';byBase=' + b.told('x') + ';inBase=' + b.inBase() + ';inBaseObject=' + b.inBaseObject();
    }
    @IsTest static void abstractBase() {
        String got;
        try { got = abstractBaseAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String byInterfaceAnswer() {
        OvFace f = new OvFaceImpl();
        OvFace g = new OvFaceSub();
        return 'impl=' + new OvFaceImpl().told('x') + ';face=' + f.told('x') + ';faceOfSub=' + g.told('x') + ';sub=' + new OvFaceSub().told('x');
    }
    @IsTest static void byInterface() {
        String got;
        try { got = byInterfaceAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String extendedInterfaceAnswer() {
        OvNarrowFace n = new OvNarrowFaceImpl();
        OvWideFace w = n;
        Object x = 'x';
        return 'narrow=' + n.told('x') + ';wide=' + w.told('x') + ';narrowObject=' + n.told(x);
    }
    @IsTest static void extendedInterface() {
        String got;
        try { got = extendedInterfaceAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String staticsAnswer() {
        return 'outside=' + OvStaticSub.told('x') + ';plain=' + OvStaticSub.plain() + ';named=' + OvStaticSub.named() + ';fromInstance=' + new OvStaticSub().fromInstance() + ';base=' + OvStaticBase.told('x');
    }
    @IsTest static void statics() {
        String got;
        try { got = staticsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String staticsNarrowInSubAnswer() {
        Object x = 'x';
        return 'outside=' + OvStaticNarrowSub.told(x) + ';plain=' + OvStaticNarrowSub.plain(x) + ';text=' + OvStaticNarrowSub.told('x');
    }
    @IsTest static void staticsNarrowInSub() {
        String got;
        try { got = staticsNarrowInSubAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String numbersAnswer() {
        return 'outside=' + new OvNumberSub().told(1) + ';viaThis=' + new OvNumberSub().viaThis() + ';plain=' + new OvNumberSub().plain() + ';long=' + new OvNumberSub().told(1L) + ';noExact=' + new OvNumberSub().exact(1);
    }
    @IsTest static void numbers() {
        String got;
        try { got = numbersAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsAnswer() {
        SObject s = new Account();
        List<SObject> l = new List<Account>();
        return 'rows=' + new OvNumberSub().rows(new List<Account>()) + ';plainRows=' + new OvNumberSub().plainRows() + ';record=' + new OvNumberSub().record(new Account()) + ';sobject=' + new OvNumberSub().record(s) + ';sobjectRows=' + new OvNumberSub().rows(l);
    }
    @IsTest static void records() {
        String got;
        try { got = recordsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String staticNumbersAnswer() {
        return 'outside=' + OvStaticNumberSub.told(1) + ';plain=' + OvStaticNumberSub.plain();
    }
    @IsTest static void staticNumbers() {
        String got;
        try { got = staticNumbersAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String staticsMoreAnswer() {
        return 'three=' + OvStaticThreeLow.told('x') + ';rows=' + OvStaticRowsSub.rows(new List<Account>()) + ';two=' + OvStaticRowsSub.two('a', 'b');
    }
    @IsTest static void staticsMore() {
        String got;
        try { got = staticsMoreAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String mixedAnswer() {
        return 'classInSub=' + new OvMixedSub().plain() + ';classInBase=' + new OvMixedTwoSub().plain() + ';objectOutside=' + new OvMixedTwoSub().told('x');
    }
    @IsTest static void mixed() {
        String got;
        try { got = mixedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String innerClassesAnswer() {
        return 'viaThis=' + new OvHolder.Part().viaThis() + ';plain=' + new OvHolder.Part().plain() + ';outside=' + new OvHolder.Part().told('x');
    }
    @IsTest static void innerClasses() {
        String got;
        try { got = innerClassesAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
