@IsTest
private class EchoT {
    static EchoThing thing(String label) {
        EchoThing made = new EchoThing();
        made.label = label;
        return made;
    }
    static String show(Object o) {
        if (o instanceof List<EchoThing>) {
            List<String> all = new List<String>();
            for (EchoThing each : (List<EchoThing>) o) {
                all.add(show(each));
            }
            return String.valueOf(all);
        }
        if (o instanceof EchoThing) {
            return 'thing ' + ((EchoThing) o).label;
        }
        if (o instanceof List<SObject>) {
            List<String> all = new List<String>();
            for (SObject each : (List<SObject>) o) {
                all.add(show(each));
            }
            return String.valueOf(all);
        }
        if (o instanceof SObject) {
            return 'record ' + ((SObject) o).get('Name');
        }
        return o instanceof Datetime && !(o instanceof Date) ? ((Datetime) o).formatGmt('yyyy-MM-dd HH:mm:ss') : String.valueOf(o);
    }
    static String run(String flowName, Map<String, Object> given) {
        try {
            Flow.Interview i = Flow.Interview.createInterview(flowName, given);
            i.start();
            return show(i.getVariableValue('result')) + ', seed ' + show(i.getVariableValue('seed'));
        } catch (Exception e) {
            return e.getTypeName() + ' ' + e.getMessage();
        }
    }
    static void all(String flowName, Object one, Object two) {
        String rows = 'ROWS';
        rows += '\nexact: ' + run(flowName, new Map<String, Object>{ 'seed' => one });
        rows += '\nother spelling: ' + run(flowName, new Map<String, Object>{ 'SEED' => one });
        rows += '\nnone: ' + run(flowName, new Map<String, Object>());
        rows += '\nexact one, other two: ' + run(flowName, new Map<String, Object>{ 'seed' => one, 'SEED' => two });
        rows += '\nother two, exact one: ' + run(flowName, new Map<String, Object>{ 'SEED' => two, 'seed' => one });
        rows += '\nother one, exact two: ' + run(flowName, new Map<String, Object>{ 'Seed' => one, 'seed' => two });
        rows += '\ntwo others: ' + run(flowName, new Map<String, Object>{ 'Seed' => one, 'SEED' => two });
        rows += '\nexact null, other two: ' + run(flowName, new Map<String, Object>{ 'seed' => null, 'SEED' => two });
        System.assert(false, rows);
    }
    @IsTest
    static void textInput() {
        all('Echo_Text', 'one', 'two');
    }
    @IsTest
    static void numberInput() {
        all('Echo_Number', 1.5, 2.5);
    }
    @IsTest
    static void currencyInput() {
        all('Echo_Currency', 1.5, 2.5);
    }
    @IsTest
    static void booleanInput() {
        all('Echo_Boolean', true, false);
    }
    @IsTest
    static void dateInput() {
        all('Echo_Date', Date.newInstance(2026, 1, 1), Date.newInstance(2026, 2, 2));
    }
    @IsTest
    static void dateTimeInput() {
        all('Echo_DateTime', Datetime.newInstanceGmt(2026, 1, 1, 1, 1, 1), Datetime.newInstanceGmt(2026, 2, 2, 2, 2, 2));
    }
    @IsTest
    static void recordInput() {
        all('Echo_Record', new Account(Name = 'one'), new Account(Name = 'two'));
    }
    @IsTest
    static void recordsInput() {
        all('Echo_Records', new List<Account>{ new Account(Name = 'one') }, new List<Account>{ new Account(Name = 'two'), new Account(Name = 'three') });
    }
    @IsTest
    static void textsInput() {
        all('Echo_Texts', new List<String>{ 'one' }, new List<String>{ 'two', 'three' });
    }
    @IsTest
    static void numbersInput() {
        all('Echo_Numbers', new List<Decimal>{ 1.5 }, new List<Decimal>{ 2.5, 3.5 });
    }
    @IsTest
    static void thingInput() {
        all('Echo_Thing', thing('one'), thing('two'));
    }
    @IsTest
    static void thingsInput() {
        all('Echo_Things', new List<EchoThing>{ thing('one') }, new List<EchoThing>{ thing('two'), thing('three') });
    }
}
