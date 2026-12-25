@IsTest
private class FloT {
    static List<String> lines = new List<String>();
    static void run(String name, Map<String, Object> given) {
        String came;
        try { Flow.Interview i = Flow.Interview.createInterview('Echo_Seed', given); i.start(); came = i.getVariableValue('result') + ' ' + i.getVariableValue('seed'); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); }
        lines.add(name + ': ' + came);
    }
    @IsTest static void inputs() {
        run('exact', new Map<String, Object>{ 'seed' => 'seed!' });
        run('otherCase', new Map<String, Object>{ 'SEED' => 'SEED!' });
        run('none', new Map<String, Object>());
        run('unknown', new Map<String, Object>{ 'nothing' => 'nothing!' });
        run('unknownAndExact', new Map<String, Object>{ 'nothing' => 'nothing!', 'seed' => 'seed!' });
        run('twoExactFirst', new Map<String, Object>{ 'seed' => 'seed!', 'SEED' => 'SEED!' });
        run('twoExactLast', new Map<String, Object>{ 'SEED' => 'SEED!', 'seed' => 'seed!' });
        run('twoOthers', new Map<String, Object>{ 'SEED' => 'SEED!', 'Seed' => 'Seed!' });
        run('twoOthersReversed', new Map<String, Object>{ 'Seed' => 'Seed!', 'SEED' => 'SEED!' });
        run('three1', new Map<String, Object>{ 'seed' => 'seed!', 'SEED' => 'SEED!', 'Seed' => 'Seed!' });
        run('three2', new Map<String, Object>{ 'seed' => 'seed!', 'Seed' => 'Seed!', 'SEED' => 'SEED!' });
        run('three3', new Map<String, Object>{ 'SEED' => 'SEED!', 'seed' => 'seed!', 'Seed' => 'Seed!' });
        run('three4', new Map<String, Object>{ 'SEED' => 'SEED!', 'Seed' => 'Seed!', 'seed' => 'seed!' });
        run('three5', new Map<String, Object>{ 'Seed' => 'Seed!', 'seed' => 'seed!', 'SEED' => 'SEED!' });
        run('three6', new Map<String, Object>{ 'Seed' => 'Seed!', 'SEED' => 'SEED!', 'seed' => 'seed!' });
        System.assert(false, 'ROWS\n' + String.join(lines, '\n'));
    }
    static void read(String name) {
        Flow.Interview i = Flow.Interview.createInterview('Echo_Seed', new Map<String, Object>{ 'seed' => 'x' }); i.start(); String came;
        try { came = '' + i.getVariableValue(name); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); }
        lines.add('read ' + name + ': ' + came);
    }
    @IsTest static void reads() {
        read('result'); read('RESULT'); read('Result'); read('SEED'); read('nothing');
        System.assert(false, 'ROWS\n' + String.join(lines, '\n'));
    }
    static void named(String name) { String came; try { Flow.Interview i = Flow.Interview.createInterview(name, new Map<String, Object>{ 'seed' => 'x' }); i.start(); came = '' + i.getVariableValue('result'); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } lines.add('flow ' + name + ': ' + came); }
    @IsTest static void names() { named('Echo_Seed'); named('ECHO_SEED'); named('echo_seed'); named('Nothing_Here'); System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    @IsTest static void constructed() {
        for (Map<String, Object> given : new List<Map<String, Object>>{ new Map<String, Object>{ 'seed' => 'seed!', 'SEED' => 'SEED!' }, new Map<String, Object>{ 'SEED' => 'SEED!', 'seed' => 'seed!' }, new Map<String, Object>{ 'SEED' => 'SEED!' } }) { String came; try { Flow.Interview.Echo_Seed i = new Flow.Interview.Echo_Seed(given); i.start(); came = i.getVariableValue('result') + ' ' + i.getVariableValue('RESULT') + ' ' + i.result; } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); } lines.add('new ' + String.join(new List<String>(given.keySet()), ' ') + ': ' + came); }
        System.assert(false, 'ROWS\n' + String.join(lines, '\n'));
    }
}
