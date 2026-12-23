@IsTest private class TieProbeValuesTest {
    static final String B = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
    @IsTest static void accentAndPunctuation() {
        List<String> v = new List<String>{'é', 'e', 'É', 'E', 'ab', 'a-b', 'a b', 'AB', 'A-B', 'ö', 'o', 'O'};
        Set<Id> ids = TieProbeKit.accounts(v);
        TieProbeKit.check('accentAndPunctuation', 'asc=a b#7|a-b#6|A-B#9|AB#8|ab#5|E#4|e#2|O#12|o#11|É#3|é#1|ö#10 desc=ö#10|é#1|É#3|O#12|o#11|E#4|e#2|AB#8|ab#5|A-B#9|a-b#6|a b#7', 'asc=' + TieProbeKit.run(B, ids) + ' desc=' + TieProbeKit.run(B + ' DESC', ids));
    }
}
