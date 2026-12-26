@IsTest
private class WayT {
    @IsTest
    static void calls() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncontrol, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('b');
                r = '' + x.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncontrol, nothing is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntwo fields after a null field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('b');
                r = '' + x.next.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull in the middle: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                r = '' + x.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.kept = null;
                r = '' + Way.kept.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null static: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.property = null;
                r = '' + Way.property.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null static property: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                r = '' + Way.noneGetter.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a getter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.noneOwn.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of an own getter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                r = '' + Way.noneGetter.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nreceiver is a getter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                r = '' + Way.none().next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a method that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                r = '' + new Way('a').next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of new: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.bareCall();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nunqualified field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.thisCall();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthis field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new WayOther('a');
                r = '' + x.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nstatic type is the base class: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.self().told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmethod of a null field gives the receiver: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                r = '' + x.self().told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmethod of a null variable gives the receiver: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + ((Way) x.next).next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncast on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.next.next).told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nparentheses: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.n == 1 ? x.next : x).next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nternary on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.next ?? x.next).next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncoalesce on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.told(Way.boomText());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe argument throws: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.told(Way.boomText());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe argument throws, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.told(x.swapNext());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe argument fills the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.told2(Way.text(), Way.value());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntwo arguments: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + Way.pair(Way.text(), x.next.next.told(Way.value()));
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncall inside an argument: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + Way.pair(x.next.next.label, Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nargument after the failing one: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next.equals(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nequals of a class without one: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.equals(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nequals, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.label + Way.text();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nleft of a plus: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.next.label == Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nleft of a comparison: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.next.n == 1 && Way.value() == 5);
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nleft of and: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.numbers[Way.index()];
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist read: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.numbers = null;
                r = '' + x.numbers[Way.index()];
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist read, the list itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.quiet(Way.text());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nvoid method: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void containers() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l;
                r = '' + l[0].told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nelement of a null list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l;
                r = '' + l[Way.index()].told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nelement of a null list, index from a method: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>{ null };
                r = '' + l[0].told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>{ null };
                r = '' + l[0].next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>();
                r = '' + l[0].told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nno such element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l;
                r = '' + l.get(0).told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist.get, the list is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>{ null };
                r = '' + l.get(0).told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist.get gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>{ null };
                r = '' + l.get(0).next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield after list.get: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Map<String, Way> m;
                r = '' + m.get('a').told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap.get, the map is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Map<String, Way> m = new Map<String, Way>();
                r = '' + m.get('a').told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap.get gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Map<String, Way> m = new Map<String, Way>();
                r = '' + m.get('a').next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield after map.get: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<List<Integer>> l = new List<List<Integer>>{ null };
                r = '' + l[0].get(Way.index());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist in a list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<List<Integer>> l;
                r = '' + l[0].get(Way.index());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist in a null list: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void safe() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                r = '' + x?.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx?.next.next, x is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x?.next.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx?.next.next, x.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x?.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx?.next, x.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                r = '' + x.next?.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.next, x is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next?.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.next, x.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('b');
                r = '' + x.next?.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.next, x.next.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next?.next?.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.next?.told, x.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('b');
                r = '' + x.next?.next?.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.next?.told, x.next.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.next?.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next.next?.told, x.next is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                r = '' + Way.none()?.next.told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnone()?.next: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next?.self().told(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.self(), then a call: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next?.numbers.add(Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.numbers.add: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                x?.numbers.add(Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx?.numbers.add, x is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next?.numbers.get(Way.index());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.numbers.get: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next?.label.replace(Way.text(), 'y');
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nx.next?.label.replace: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void platform() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers.add(Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist add: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers.add(Way.index(), Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist add at an index: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.numbers = null;
                x.numbers.add(Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist add, the list itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.numbers.get(Way.index());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist get: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers.set(Way.index(), Way.value());
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist set: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.numbers.remove(Way.index());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist remove: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers.addAll(new List<Integer>{ Way.value() });
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist addAll: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.numbers.size();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist size: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.words.add(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nset add: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.words.contains(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nset contains: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.byName.put(Way.text(), Way.value());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.byName = null;
                r = '' + x.byName.put(Way.text(), Way.value());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap put, the map itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.byName.get(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap get: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.byName.containsKey(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmap containsKey: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.label.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntext indexOf: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.label.replace(Way.text(), Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntext replace: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.label.equals(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntext equals: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.label = null;
                r = '' + x.label.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntext itself null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.label = null;
                r = '' + x.label.trim().indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nchained text: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.label = null;
                r = '' + x.label.replace(Way.text(), 'y').trim();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nchained text, the first call has the argument: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.day.addDays(Way.value());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ndate addDays: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.n.format() + Way.text();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnumber format: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void records() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.record.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord put, the holder is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.record.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord put, the record is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.next.record.get(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord get, the holder is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.record.Name = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord field set, the holder is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.record.Name = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord field set, the record is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.record.Name += Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord field add to, the holder is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + x.record.Name.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null record then a call: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, Parent.put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.Parent.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, Parent.Parent.put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                a.Parent.Name = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, Parent.Name set: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                a.Parent.Parent.Name = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, Parent.Parent.Name set: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.Parent.Name.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, Parent.Name then a call: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.getSObject('Parent').put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, getSObject then put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.getSObject('Parent').getSObject('Parent').put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, getSObject twice then put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                r = '' + a.Site.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, field that is not set: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'one');
                a.Contacts.add(new Contact(LastName = Way.text()));
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmade, child list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                r = '' + a.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, Parent.put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                r = '' + a.Parent.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, Parent.Parent.put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                a.Parent.Name = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, Parent.Name set: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                r = '' + a.Name.indexOf(Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, field then a call: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                r = '' + a.Name + Way.text();
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, field left of a plus: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id FROM Account LIMIT 1];
                a.Name += Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnot queried, field add to: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id, Parent.Name FROM Account LIMIT 1];
                r = '' + a.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nqueried, empty parent, put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                insert new Account(Name = 'one');
                Account a = [SELECT Id, Parent.Parent.Name FROM Account LIMIT 1];
                r = '' + a.Parent.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nqueried, empty parent, Parent.Parent.put: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account p = new Account(Name = 'up');
                insert p;
                insert new Account(Name = 'one', ParentId = p.Id);
                Account a = [SELECT Id, Parent.Name FROM Account WHERE Name = 'one' LIMIT 1];
                r = '' + a.Parent.Parent.put('Name', Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nqueried, parent, its parent not queried: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void targets() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                x.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                x.next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a field of a null variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.kept = null;
                Way.kept.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null static: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.kept = null;
                Way.kept.next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a field of a null static: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.noneGetter.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a getter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.noneGetter.next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a field of a getter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.none().label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a method that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.none().next.label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a field of a method that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.bareSet();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nunqualified: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.thisSet();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthis: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.prop = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nproperty: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.setterText = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nproperty with a setter: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.setterText = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nproperty with a setter of a field of a field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next = Way.make();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nobject: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.label = Way.boomText();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value throws: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.label = Way.boomText();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value throws, deeper: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers[Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.numbers = null;
                x.numbers[Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the list itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Integer> l;
                l[Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the variable is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers[Way.index()] = Way.boom();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the value throws: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.none().numbers[Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element of a method that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<List<Integer>> l;
                l[Way.index()][Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist in a null list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<List<Integer>> l = new List<List<Integer>>{ null };
                l[Way.index()][Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull list in a list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Way> l = new List<Way>{ null };
                l[Way.index()].label = Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nfield of a null element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>();
                l[Way.index()] = Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nno such element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                r = '' + (x.next.label = Way.text());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nassignment as a value: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void compound() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nplus: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nplus, deeper: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.n -= Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nminus: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.label += Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ntext: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.prop += Way.text();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nproperty: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x;
                x.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.kept = null;
                Way.kept.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull static: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.noneGetter.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ngetter that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.none().n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nmethod that gives null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.n += Way.boom();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value throws: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.n = null;
                x.n += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull number in the field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.label = null;
                x.label += Way.text();
                r = x.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull text in the field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers[Way.index()] += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.numbers = null;
                x.numbers[Way.index()] += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the list itself is null: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>{ null };
                l[Way.index()] += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nnull number in the list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                List<Integer> l = new List<Integer>();
                l[Way.index()] += Way.value();
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nno such element: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.n++;
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nincrement: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                ++x.next.n;
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nincrement before: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next.n++;
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nincrement, deeper: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers[Way.index()]++;
                r = 'done';
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nincrement of a list element: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void filled() {
        String rows = 'ROWS';
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.label = x.swapNext().label + '!';
                r = x.next.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value fills the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.next = x.swapNext();
                r = '' + (x.next.next === x.next) + ' ' + x.next.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value fills it, deeper: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x.next;
                x.next.label = x.swapNext().label + '!';
                r = old.label + ' ' + x.next.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value replaces the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x;
                x.next.label = (x = new Way('b')).label;
                r = old.next.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value replaces the variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x;
                Way b = new Way('b');
                b.next = new Way('bnext');
                x.next.label = (x = b).label;
                r = old.next.label + ' ' + b.next.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value replaces the variable, both have the field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                Way old = x;
                Way b = new Way('b');
                x.label = (x = b).label + '!';
                r = old.label + ' ' + b.label;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe value replaces the variable, one step: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                Way old = x;
                Way b = new Way('b');
                b.n = 10;
                x.n += (x = b).n;
                r = old.n + ' ' + b.n;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound, the value replaces the variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x;
                Way b = new Way('b');
                b.next = new Way('bnext');
                b.next.n = 10;
                x.next.n += (x = b).next.n;
                r = old.next.n + ' ' + b.next.n;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound, the value replaces the variable, both have the field: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x;
                Way b = new Way('b');
                b.next = new Way('bnext');
                x.next.numbers[0] = (x = b).n + 8;
                r = old.next.numbers + ' ' + b.next.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the value replaces the variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x;
                Way b = new Way('b');
                b.next = new Way('bnext');
                x.next.prop = (x = b).label;
                r = old.next.prop + ' ' + b.next.prop;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nproperty, the value replaces the variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Account a = new Account(Name = 'a');
                Account old = a;
                Account b = new Account(Name = 'b');
                a.Name = (a = b).Name + '!';
                r = old.Name + ' ' + b.Name;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nrecord field, the value replaces the variable: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x.next;
                x.next.numbers[0] += x.swapNext().n + 5;
                r = old.numbers + ' ' + x.next.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound list element, the value replaces the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                List<Integer> old = x.numbers;
                x.numbers[0] += (x.numbers = new List<Integer>{ 7 }).size();
                r = old + ' ' + x.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound list element, the value replaces the list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                List<Integer> old = x.numbers;
                x.numbers[0] = (x.numbers = new List<Integer>{ 7 }).size();
                r = old + ' ' + x.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the value replaces the list: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way.kept = new Way('old');
                Way old = Way.kept;
                Way.kept.n += (Way.kept = new Way('new')).n + 5;
                r = old.n + ' ' + Way.kept.n;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound static, the value replaces it: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.n += x.swapNext().n;
                r = '' + x.next.n;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound, the value fills the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x.next;
                x.next.n += x.swapNext().n + 5;
                r = old.n + ' ' + x.next.n;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\ncompound, the value replaces the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next.numbers[0] = x.swapNext().n + 6;
                r = '' + x.next.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the value fills the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                Way old = x.next;
                x.next.numbers[0] = x.swapNext().n + 6;
                r = old.numbers + ' ' + x.next.numbers;
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nlist element, the value replaces the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        {
            Way.trail = '';
            String r = '';
            try {
                Way x = new Way('a');
                x.next = new Way('old');
                x.next.next = new Way('old2');
                r = '' + x.next.next.told(x.swapNext());
            } catch (Exception e) {
                r += Way.said(e);
            }
            rows += '\nthe argument replaces the field on the way: ' + r + ' [' + Way.trail + ']';
        }
        System.assert(false, rows);
    }
}
