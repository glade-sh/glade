@IsTest
private class TurnCompoundT {
    @IsTest
    static void listElement() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[Turn.index()] += Turn.value();
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementMinus() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[Turn.index()] -= Turn.value();
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementText() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<String> l = new List<String>{ 'a' };
                l[Turn.index()] += Turn.text();
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementAfter() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[Turn.index()]++;
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void beforeListElement() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                ++l[Turn.index()];
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementBeforeAsValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                Integer v = l[Turn.index()]++;
                r = v + ' ' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listOfACall() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().numbers[Turn.index()] += Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listOfACallAfter() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().numbers[Turn.index()]++;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listOutOfBounds() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[3] += Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullList() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l;
                l[Turn.index()] += Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfACall() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().n += Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfACallAfter() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().n++;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void beforeFieldOfACall() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer v = ++Turn.make().n;
                r = '' + v;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfANullLocal() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                x.n += Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                x.n += (x.n = 10);
                r = '' + x.n;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfALocalReplaced() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                Turn y = x;
                x.n += (x = new Turn('b')).n + 10;
                r = y.n + ' ' + x.n;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                i += (i = 5);
                r = '' + i;
                i += i++;
                r += ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void textChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                String s = 'a';
                s += (s = 'b') + s;
                r = s;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.kept = new Turn('a');
                Turn.kept.n += Turn.swap().n;
                r = '' + Turn.kept.n;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void indexChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1, 2, 3 };
                Integer i = 0;
                l[i] += i = 2;
                r = l + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void indexIncremented() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1, 2, 3 };
                Integer i = 0;
                l[i++] += 10;
                r = l + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[0] += (l[0] = 10);
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listReplacedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                List<Integer> k = l;
                l[0] += (l = new List<Integer>{ 7 }).size();
                r = k + ' ' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordField() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Account> l = new List<Account>{ new Account(Name = 'a') };
                l[Turn.index()].Name += Turn.text();
                r = l[0].Name;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordFieldChangedByTheValue() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'a');
                a.Name += (a.Name = 'b');
                r = a.Name;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrow: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
}
