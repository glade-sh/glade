@IsTest
private class TurnT {
    @IsTest
    static void receivers() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = x.told(x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = ((Turn) x).told(x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal through Object cast: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = x.told(x = new TurnOther('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal overridden: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = x.told2(Turn.text(), x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal second argument: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = x.told(x = null);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal set to null: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                r = x.told(x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull local filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                r = x.told(Turn.text());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull local, argument runs: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                r = '' + x?.told(Turn.text());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull safe, argument runs: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                r = '' + x?.told(x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull safe filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.kept = new Turn('old');
                r = Turn.kept.told(Turn.swap());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nstatic: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.kept = null;
                r = Turn.kept.told(Turn.swap());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull static filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.property = new Turn('old');
                r = Turn.property.told(Turn.swapProperty());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nstatic property: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                x.next = new Turn('old');
                r = x.next.told(x.swapNext());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                r = x.next.told(x.swapNext());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull field filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                x.next = new Turn('old');
                r = x.nextTold();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nown field: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                r = x.nextTold();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nown null field filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                x.next = new Turn('old');
                r = x.thisNextTold();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nthis field: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('a');
                x.next = new Turn('old');
                Turn y = new Turn('b');
                y.next = new Turn('new');
                r = x.next.told(x = y);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nholder replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.many = new List<Turn>{ new Turn('old') };
                r = Turn.many[0].told(Turn.swapMany());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist element: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.many = new List<Turn>{ new Turn('old') };
                r = Turn.many.get(0).told(Turn.swapMany());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist get: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.many = new List<Turn>{ new Turn('old') };
                r = Turn.many[0].told(Turn.swapList());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                r = Turn.make().told(Turn.text());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nmethod receiver: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                r = Turn.none().told(Turn.text());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull method receiver: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = x.label + ' ' + (x = new Turn('new')).label + ' ' + x.label;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nconcat: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void platformReceivers() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                String s = 'old';
                r = s.replace('o', s = 'new');
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nString: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                String s;
                r = s.replace('o', s = 'new');
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull String filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                String s;
                r = s.replace('o', Turn.text());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull String, argument runs: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a = new List<Integer>();
                List<Integer> b = a;
                List<Integer> c = new List<Integer>{ 7 };
                a.add((a = c).size());
                r = b + ' ' + c;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nList add: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a = new List<Integer>{ 9 };
                a.add(Turn.index(), Turn.value());
                r = '' + a;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nList add at index: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a;
                a.add((a = new List<Integer>{ 7 }).size());
                r = '' + a;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull List filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a;
                a.add(Turn.value());
                r = '' + a;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull List, argument runs: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Map<String, Integer> m = new Map<String, Integer>();
                Map<String, Integer> k = m;
                m.put(Turn.text(), (m = new Map<String, Integer>{ 'n' => 1 }).size() + Turn.value());
                r = k + ' ' + m;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nMap put: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Set<Integer> a = new Set<Integer>{ 1 };
                r = '' + a.contains((a = new Set<Integer>{ 2, 3 }).size());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nSet contains: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'old');
                Account b = a;
                a.put('Name', (a = new Account(Name = 'new')).Name + '!');
                r = b.Name + ' ' + a.Name;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nSObject put: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'old');
                r = '' + a.get((a = new Account(Name = 'new')).Name == 'new' ? 'Name' : 'Site');
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nSObject get: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a;
                a.put(Turn.text(), Turn.value());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull SObject, argument runs: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = '' + Math.max(i, i = 5) + ' ' + Math.max(i = 2, i);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nInteger format: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Date d = Date.newInstance(2026, 1, 1);
                r = '' + d.addDays((d = Date.newInstance(2020, 1, 1)).day()).year();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nDate addDays: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void arguments() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = Turn.labels(x, x = new Turn('new'));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal then assigned: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                r = Turn.labels(x = new Turn('new'), x);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nassigned then local: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = Turn.pair(i, i = 5) + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\ninteger then assigned: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = Turn.pair(i++, i++) + ' ' + Turn.pair(++i, i) + ' ' + Turn.pair(i, i++) + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nincrements: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = '' + (i + (i = 5)) + ' ' + ((i = 2) + i) + ' ' + (i++ + i++) + ' ' + (i + i++);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nsum with assignment: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                String s = 'a';
                r = s + (s = 'b') + s;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\ntext with assignment: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = (i == (i = 2)) + ' ' + ((i = 3) == i) + ' ' + (i < (i = 9));
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\ncompare with assignment: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = '' + new List<Integer>{ i, i = 5, i++, i };
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist literal: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = '' + new Map<Integer, Integer>{ i => i = 5, ++i => i };
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nmap literal: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                String s = 'a';
                Account a = new Account(Name = s, Site = s = 'b', Phone = s);
                r = a.Name + a.Site + a.Phone;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrecord fields: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a = new List<Integer>{ 10, 20, 30 };
                Integer i = 0;
                r = '' + (a[i] + a[i = 1] + a[i]);
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nindex then assigned: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> a = new List<Integer>{ 10, 20 };
                r = '' + a[(a = new List<Integer>{ 1, 2, 3 }).size() - 2];
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist then replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                r = '' + ((i = 2) == 2 ? i : 0) + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nternary: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                r = new Turn(Turn.text()).told(Turn.value());
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nconstructor: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void assignments() {
        String rows = 'ROWS';
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().label = Turn.text();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a call: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.none().label = Turn.text();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a null call: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                x.label = Turn.text();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a null local: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x = new Turn('old');
                Turn y = x;
                x.label = (x = new Turn('new')).label + '!';
                r = y.label + ' ' + x.label;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a local replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.kept = new Turn('old');
                Turn y = Turn.kept;
                Turn.kept.label = Turn.swap().label + '!';
                r = y.label + ' ' + Turn.kept.label;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a static replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn x;
                x.label = (x = new Turn('new')).label + '!';
                r = x.label;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nfield of a null local filled: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'old');
                Account b = a;
                a.Name = (a = new Account(Name = 'new')).Name + '!';
                r = b.Name + ' ' + a.Name;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrecord field replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Account a;
                a.Name = Turn.text();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nrecord field of null: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[Turn.index()] = Turn.value();
                r = '' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist element: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 0, 0, 0 };
                Integer i = 0;
                l[i] = i = 2;
                r = l + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist element index changed: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 0, 0, 0 };
                Integer i = 0;
                l[i++] = i;
                r = l + ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist element index incremented: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 0 };
                List<Integer> k = l;
                l[0] = (l = new List<Integer>{ 7 }).size();
                r = k + ' ' + l;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist replaced: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[3] = Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist element out of bounds: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l;
                l[Turn.index()] = Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nnull list: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn.make().numbers[Turn.index()] = Turn.value();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlist of a call: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ 1 };
                l[Turn.index()] = Turn.boom();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nvalue throws: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Turn a = new Turn('a');
                Turn b = new Turn('b');
                Turn.make().label = Turn.make().label = Turn.text();
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nchain: ' + r + ' [' + Turn.trail + ']';
        }
        {
            Turn.trail = '';
            String r = '';
            try {
                Integer i = 1;
                i = i++ + i;
                r = '' + i;
                i = i++;
                r += ' ' + i;
            } catch (Exception e) {
                r += e.getTypeName();
            }
            rows += '\nlocal from itself: ' + r + ' [' + Turn.trail + ']';
        }
        System.assert(false, rows);
    }
}
