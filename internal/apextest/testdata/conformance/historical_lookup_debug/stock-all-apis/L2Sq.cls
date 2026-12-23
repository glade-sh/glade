@IsTest
private class L2Sq {
    static void run(String type) {
        List<String> out = new List<String>();
        try { out.add('count=' + Database.countQuery('SELECT COUNT() FROM ' + type)); } catch (Exception e) { out.add('count=' + e.getTypeName()); }
        try {
            String who = ''; Integer n = 0;
            for (SObject row : Database.query('SELECT Id, CreatedById FROM ' + type + ' ORDER BY Id')) {
                Object maker = row.get('CreatedById'); n++;
                if (n <= 60) who += maker == null ? 'n' : maker == UserInfo.getUserId() ? 'u' : 'o';
            }
            out.add('rows=' + n + ' owners=' + who);
        } catch (Exception e) { out.add('rows=' + e.getTypeName()); }
        try { out.add('two=' + Database.query('SELECT Id FROM ' + type + ' ORDER BY Id LIMIT 2').size()); } catch (Exception e) { out.add('two=' + e.getTypeName()); }
        System.assert(false, String.join(out, '\n'));
    }
    @IsTest static void app() { run('AppDefinition'); }
    @IsTest static void cal() { run('Calendar'); }
    @IsTest static void view() { run('ListView'); }
    @IsTest static void feed() { run('CaseFeed'); }
}
