@IsTest private class TieProbeLimitsTest {
    static final String B = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
    static final String C = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity';
    @IsTest static void boundary2L() {
        Set<Id> e8 = TieProbeKit.accounts(TieProbeKit.names(8));
        String out = 'n8l4=' + TieProbeKit.run(B + ' LIMIT 4', e8) + ' n8l4d=' + TieProbeKit.run(B + ' DESC LIMIT 4', e8);
        TieProbeKit.tag.clear();
        Set<Id> n9 = TieProbeKit.accounts(TieProbeKit.names(9));
        out += ' n9l4=' + TieProbeKit.run(B + ' LIMIT 4', n9);
        TieProbeKit.check('boundary2L', 'n8l4=q#7|Q#4|R#6|r#1 n8l4d=Ss#2|sS#5|S#8|s#3 n9l4=q#7|Q#4|R#6|r#1', out);
    }
    @IsTest static void boundary41() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(41));
        TieProbeKit.check('boundary41', 'l20=Q#4|Q#12|Q#28|q#31|q#7|q#15|Q#36|Q#20|q#39|q#23|R#14|R#6|r#25|R#38|r#1|r#33|r#9|R#30|r#17|R#22 l21=Q#20|Q#12|q#15|Q#4|q#31|q#39|q#7|Q#28|Q#36|q#23|r#1|R#6|r#9|R#14|r#17|R#22|r#25|R#30|r#33|R#38|r#41', 'l20=' + TieProbeKit.run(B + ' LIMIT 20', ids) + ' l21=' + TieProbeKit.run(B + ' LIMIT 21', ids));
    }
    @IsTest static void heap60() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(60));
        TieProbeKit.check('heap60', 'l10=Q#28|Q#36|q#15|q#23|q#31|q#7|Q#4|Q#12|Q#20|q#39 l10d=Ss#26|Ss#34|sS#21|sS#5|Ss#18|sS#29|Ss#2|sS#13|Ss#10|sS#37', 'l10=' + TieProbeKit.run(B + ' LIMIT 10', ids) + ' l10d=' + TieProbeKit.run(B + ' DESC LIMIT 10', ids));
    }
    @IsTest static void heapNulls() {
        Set<Id> ids = TieProbeKit.cities(TieProbeKit.withNulls(12));
        TieProbeKit.check('heapNulls', 'l5=null#7|null#10|null#2|Q#4|Q#12 l5d=null#7|null#10|null#2|sS#5|s#3 l5nl=Q#12|Q#4|r#9|r#1|R#6', 'l5=' + TieProbeKit.run(C + ' LIMIT 5', ids) + ' l5d=' + TieProbeKit.run(C + ' DESC LIMIT 5', ids) + ' l5nl=' + TieProbeKit.run(C + ' NULLS LAST LIMIT 5', ids));
    }
    @IsTest static void offsetZero() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        TieProbeKit.check('offsetZero', 'o0=Q#4|q#7|Q#12|r#1|R#6|r#9|s#3|S#8|s#11|Ss#2|sS#5|Ss#10 l4o0=Q#4|q#7|Q#12|r#1 l4o0d=Ss#10|sS#5|Ss#2|s#11', 'o0=' + TieProbeKit.run(B + ' OFFSET 0', ids) + ' l4o0=' + TieProbeKit.run(B + ' LIMIT 4 OFFSET 0', ids) + ' l4o0d=' + TieProbeKit.run(B + ' DESC LIMIT 4 OFFSET 0', ids));
    }
    @IsTest static void typedWindows() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        String out = 'l5=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name LIMIT 5])
            + ' l5d=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC LIMIT 5])
            + ' l3o2=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name LIMIT 3 OFFSET 2]);
        Integer lim = 5;
        out += ' bindl5=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name LIMIT :lim]);
        TieProbeKit.check('typedWindows', 'l5=Q#12|q#7|Q#4|r#1|R#6 l5d=Ss#10|sS#5|Ss#2|s#3|S#8 l3o2=Q#12|r#1|R#6 bindl5=Q#12|q#7|Q#4|r#1|R#6', out);
    }
}
