// Copies of records that name each other: which record is where, and whom a write reaches.
public class CycRun {
    static String name(SObject a) {
        return a == null ? 'null' : String.valueOf(a.get('Name'));
    }
    static String is(SObject a, Map<String, SObject> known) {
        if (a == null) {
            return 'null';
        }
        List<String> found = new List<String>();
        for (String key : new List<String>{ 'one', 'two', 'copy', 'copy.Parent' }) {
            if (known.get(key) === a) {
                found.add(key);
            }
        }
        return found.isEmpty() ? 'another record' : String.join(found, '=');
    }

    public static String look(Account copy, Account one, Account two) {
        String answer = 'ROWS\nnames: ' + name(copy) + ' / ' + name(copy.Parent) + ' / ' + name(copy.Parent?.Parent) + ' / ' + name(copy.Parent?.Parent?.Parent);
        Map<String, SObject> known = new Map<String, SObject>{ 'one' => one, 'two' => two, 'copy' => copy, 'copy.Parent' => copy.Parent };
        answer += '\nrecords: ' + is(copy, known) + ' / ' + is(copy.Parent, known) + ' / ' + is(copy.Parent?.Parent, known) + ' / ' + is(copy.Parent?.Parent?.Parent, known);
        answer += '\nwrite 1: ' + write(1, copy, one, two);
        answer += '\nwrite 2: ' + write(2, copy, one, two);
        answer += '\nwrite 3: ' + write(3, copy, one, two);
        copy.Name = 'top';
        answer += '\nwrite 0: ' + state(copy, one, two);
        one.Name = 'late1';
        two.Name = 'late2';
        answer += '\noriginals written: ' + state(copy, one, two);
        return answer;
    }
    static String state(Account copy, Account one, Account two) {
        return 'one ' + name(one) + ' two ' + name(two) + ' copy ' + name(copy) + ' / ' + name(copy.Parent) + ' / ' + name(copy.Parent?.Parent) + ' / ' + name(copy.Parent?.Parent?.Parent);
    }
    static String write(Integer depth, Account copy, Account one, Account two) {
        String thrown = '';
        if (copy.Parent == null || (depth > 1 && copy.Parent.Parent == null) || (depth > 2 && copy.Parent.Parent.Parent == null)) {
            return state(copy, one, two) + ' no record to write to';
        }
        try {
            if (depth == 1) {
                copy.Parent.Name = 'w1';
            } else if (depth == 2) {
                copy.Parent.Parent.Name = 'w2';
            } else {
                copy.Parent.Parent.Parent.Name = 'w3';
            }
        } catch (Exception e) {
            thrown = ' ' + e.getTypeName();
        }
        return state(copy, one, two) + thrown;
    }
}
