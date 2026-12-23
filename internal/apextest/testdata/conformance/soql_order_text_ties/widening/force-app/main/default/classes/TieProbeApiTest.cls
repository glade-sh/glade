@IsTest private class TieProbeApiTest {
    static final String B = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
    static final String C = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity';
    @IsTest static void sizes() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        String out = 'n12=' + TieProbeKit.run(B, ids) + ' n12d=' + TieProbeKit.run(B + ' DESC', ids);
        TieProbeKit.tag.clear();
        Set<Id> big = TieProbeKit.accounts(TieProbeKit.names(41));
        out += ' n41=' + TieProbeKit.run(B, big);
        TieProbeKit.tag.clear();
        Set<Id> sixty = TieProbeKit.accounts(TieProbeKit.names(60));
        out += ' n60d=' + TieProbeKit.run(B + ' DESC', sixty);
        TieProbeKit.check('sizes', 'n12=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 n12d=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7 n41=Q#20|Q#12|q#15|Q#4|q#31|q#39|q#7|Q#28|Q#36|q#23|r#1|R#6|r#9|R#14|r#17|R#22|r#25|R#30|r#33|R#38|r#41|s#3|S#24|s#27|S#8|S#40|S#32|S#16|s#35|s#19|s#11|sS#21|Ss#10|Ss#2|sS#37|Ss#26|Ss#34|sS#13|sS#29|Ss#18|sS#5 n60d=Ss#34|sS#5|Ss#18|sS#37|Ss#10|sS#21|Ss#2|Ss#50|sS#13|Ss#58|Ss#26|Ss#42|sS#53|sS#29|sS#45|S#8|S#32|s#3|s#35|s#43|S#40|s#11|S#56|s#59|S#16|s#19|s#51|S#24|s#27|S#48|R#46|R#6|r#9|R#14|r#17|R#22|r#25|R#30|r#33|R#38|r#41|r#1|r#49|R#54|r#57|Q#60|q#47|Q#28|q#7|q#23|Q#20|Q#52|q#15|Q#4|q#55|Q#12|q#39|Q#36|Q#44|q#31', out);
    }
    @IsTest static void windowsAndNulls() {
        Set<Id> ids = TieProbeKit.accounts(new List<String>{'b','B','a','A','SERVICE','Service','service'});
        String out = 'l3=' + TieProbeKit.run(B + ' LIMIT 3', ids) + ' l2o1=' + TieProbeKit.run(B + ' LIMIT 2 OFFSET 1', ids) + ' o2d=' + TieProbeKit.run(B + ' DESC OFFSET 2', ids);
        TieProbeKit.tag.clear();
        Set<Id> cityIds = TieProbeKit.cities(TieProbeKit.withNulls(12));
        out += ' nulls=' + TieProbeKit.run(C, cityIds) + ' nullsd=' + TieProbeKit.run(C + ' DESC NULLS LAST', cityIds);
        TieProbeKit.check('windowsAndNulls', 'l3=A#4|a#3|B#2 l2o1=A#4|b#1 o2d=SERVICE#5|B#2|b#1|A#4|a#3 nulls=null#2|null#7|null#10|Q#12|Q#4|r#9|R#6|r#1|s#11|s#3|S#8|sS#5 nullsd=sS#5|s#3|s#11|S#8|r#1|r#9|R#6|Q#12|Q#4|null#10|null#7|null#2', out);
    }
    @IsTest static void relayChain() {
        TieProbeKit.check('relayChain', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7 l5=Q#12|q#7|Q#4|r#1|R#6', TieProbeRelay50.go(TieProbeKit.accounts(TieProbeKit.names(12))));
    }
}
