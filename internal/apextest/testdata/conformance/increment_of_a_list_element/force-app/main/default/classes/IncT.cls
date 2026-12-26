@IsTest
private class IncT {
    @IsTest
    static void plain() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.plain[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.plain[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void plainSecond() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[1]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[1]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.plain[1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.plain[1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[1] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[1] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[1] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void auto() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                Inc.auto[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                Inc.auto[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                ++Inc.auto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                --Inc.auto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                Inc.auto[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                Inc.auto[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                Inc.auto[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void autoNull() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                Inc.auto[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                Inc.auto[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                ++Inc.auto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                --Inc.auto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                Inc.auto[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                Inc.auto[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc.auto = null;
            String r = 'done';
            try {
                Inc.auto[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.auto + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void getter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.getter[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.getter[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.fresh[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.fresh[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.fresh[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.fresh[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.fresh[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.fresh[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.fresh[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + '' + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void none() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.none[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.none[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.none[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.none[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.none[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.none[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + '' + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.none[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + '' + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapGet() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('a')[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('a')[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.lists.get('a')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.lists.get('a')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('a')[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('a')[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('a')[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapGetNothing() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('b')[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('b')[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.lists.get('b')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.lists.get('b')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('b')[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('b')[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.lists.get('b')[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nested() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested[0][1]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested[0][1]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.nested[0][1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.nested[0][1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested[0][1] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested[0][1] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested[0][1] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nestedGet() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested.get(0)[1]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested.get(0)[1]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.nested.get(0)[1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.nested.get(0)[1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested.get(0)[1] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested.get(0)[1] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.nested.get(0)[1] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.nested + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void method() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getKept()[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getKept()[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.getKept()[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.getKept()[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getKept()[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getKept()[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getKept()[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void decimals() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.decimals[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.decimals[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.decimals[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.decimals[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.decimals[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.decimals[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.decimals[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.decimals + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void doubles() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.doubles[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.doubles[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.doubles[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.doubles[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.doubles[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.doubles[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.doubles[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.doubles + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void longs() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.longs[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.longs[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.longs[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.longs[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.longs[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.longs[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.longs[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.longs + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void own() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.own[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.own[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++i.own[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --i.own[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.own[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.own[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.own[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownAuto() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownAuto[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownAuto[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++i.ownAuto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --i.ownAuto[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownAuto[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownAuto[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownAuto[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.ownAuto + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetter[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetter[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++i.ownGetter[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --i.ownGetter[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetter[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetter[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetter[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.ownGetter + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownOfStaticGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.one.own[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.one.own[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfStaticGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.n++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.n--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.one.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.one.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.n += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.n -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.n = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfMethod() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.getOne().n++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.getOne().n--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.getOne().n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.getOne().n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.getOne().n += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.getOne().n -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.getOne().n = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfOwnGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownOne.n++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownOne.n--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++i.ownOne.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --i.ownOne.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownOne.n += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownOne.n -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownOne.n = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfTwoGetters() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownOne.n++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownOne.n--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.one.ownOne.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.one.ownOne.n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownOne.n += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownOne.n -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownOne.n = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void propertyOfStaticGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownN++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownN--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.one.ownN;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.one.ownN;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownN += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownN -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.ownN = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownProperty() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownN++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownN--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++i.ownN;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --i.ownN;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownN += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownN -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownN = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordFieldOfStaticGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.recordGetter.NumberOfEmployees++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.recordGetter.NumberOfEmployees--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.recordGetter.NumberOfEmployees;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.recordGetter.NumberOfEmployees;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.recordGetter.NumberOfEmployees += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.recordGetter.NumberOfEmployees -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.recordGetter.NumberOfEmployees = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordFieldOfTheElementOfAGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[Inc.one.own[0] - 1]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[Inc.one.own[0] - 1]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.one.own[Inc.one.own[0] - 1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.one.own[Inc.one.own[0] - 1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[Inc.one.own[0] - 1] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[Inc.one.own[0] - 1] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.one.own[Inc.one.own[0] - 1] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfElement() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[0].n++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[0].n--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.many[0].n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.many[0].n;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[0].n += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[0].n -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[0].n = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.n + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownOfElement() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[Inc.index()].own[Inc.index()]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[Inc.index()].own[Inc.index()]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                ++Inc.many[Inc.index()].own[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                --Inc.many[Inc.index()].own[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[Inc.index()].own[Inc.index()] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[Inc.index()].own[Inc.index()] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.many[Inc.index()].own[Inc.index()] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void index() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[Inc.index()]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[Inc.index()]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.plain[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.plain[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[Inc.index()] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[Inc.index()] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[Inc.index()] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void getterAndIndex() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[Inc.index()]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[Inc.index()]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.getter[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.getter[Inc.index()];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[Inc.index()] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[Inc.index()] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.getter[Inc.index()] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void outOfBounds() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[7]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[7]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.plain[7];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.plain[7];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[7] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[7] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[7] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void negative() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[-1]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[-1]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.plain[-1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.plain[-1];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[-1] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[-1] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.plain[-1] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullIndex() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                Inc.plain[at]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                Inc.plain[at]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                ++Inc.plain[at];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                --Inc.plain[at];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                Inc.plain[at] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                Inc.plain[at] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Integer at = null;
            String r = 'done';
            try {
                Inc.plain[at] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullElement() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.holes[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.holes[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.holes[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.holes[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.holes[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.holes[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.holes[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.holes + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordField() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.records[0].NumberOfEmployees++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.records[0].NumberOfEmployees--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                ++Inc.records[0].NumberOfEmployees;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                --Inc.records[0].NumberOfEmployees;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.records[0].NumberOfEmployees += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.records[0].NumberOfEmployees -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                Inc.records[0].NumberOfEmployees = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.records[0].NumberOfEmployees + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void local() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                rows1[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                rows1[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                ++rows1[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                --rows1[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                rows1[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                rows1[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                rows1[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localNullElement() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                rows1[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                rows1[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                ++rows1[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                --rows1[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                rows1[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                rows1[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ null };
            String r = 'done';
            try {
                rows1[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localOfMap() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                m.get('a')[0]++;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                m.get('a')[0]--;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                ++m.get('a')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                --m.get('a')[0];
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                m.get('a')[0] += 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                m.get('a')[0] -= 2;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + m + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Map<String, List<Integer>> m = new Map<String, List<Integer>>{ 'a' => new List<Integer>{ 1, 5 } };
            String r = 'done';
            try {
                m.get('a')[0] = 7;
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + m + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void thisInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownGetterInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.ownGetterInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void thisGetterInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.thisGetterInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                Inc.staticGetterInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void indexInside() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside0();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside1();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside2();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside3();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside4();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside5();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            Inc i = new Inc();
            String r = 'done';
            try {
                i.indexInside6();
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + i.own + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopPlain() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[0]++) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[0]--) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; ++Inc.plain[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; --Inc.plain[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopPlainAssigned() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[0] += 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[0] -= 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[0] = 7) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopGetter() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.getter[0]++) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.getter[0]--) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; ++Inc.getter[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; --Inc.getter[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopGetterAssigned() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.getter[0] += 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.getter[0] -= 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.getter[0] = 7) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopIndex() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[Inc.index()]++) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[Inc.index()]--) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; ++Inc.plain[Inc.index()]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; --Inc.plain[Inc.index()]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopIndexAssigned() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[Inc.index()] += 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[Inc.index()] -= 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.plain[Inc.index()] = 7) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopMapGet() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.lists.get('a')[0]++) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.lists.get('a')[0]--) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; ++Inc.lists.get('a')[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; --Inc.lists.get('a')[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopMapGetAssigned() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.lists.get('a')[0] += 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.lists.get('a')[0] -= 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; Inc.lists.get('a')[0] = 7) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + Inc.lists + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopLocal() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; rows1[0]++) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx++: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; rows1[0]--) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx--: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; ++rows1[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n++x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; --rows1[0]) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\n--x: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void stepOfALoopLocalAssigned() {
        String rows = 'ROWS';
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; rows1[0] += 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx += 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; rows1[0] -= 2) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx -= 2: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        {
            Inc.asked = 0;
            List<Integer> rows1 = new List<Integer>{ 1, 5 };
            String r = 'done';
            try {
                for (Integer i = 0; i < 2; rows1[0] = 7) { i++; }
            } catch (Exception e) {
                r = Inc.said(e);
            }
            Integer asked = Inc.asked;
            rows += '\nx = 7: ' + r + ' ' + rows1 + ' asked ' + asked;
        }
        System.assert(false, rows);
    }
}
