@IsTest
private class Knot62T {
    @IsTest
    static void forms() {
        String rows = 'ROWS';
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                Knot62 fresh = new Knot62('fresh');
                kept.link.link = fresh;
                r = kept.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n1: ' + r;
        }
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                kept.link.link = new Knot62('fresh');
                r = kept.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n2: ' + r;
        }
        {
            String r;
            try {
                Knot62 a = new Knot62('a');
                Knot62 b = new Knot62('b');
                a.link = b;
                b.link = a;
                a.link.link.link = new Knot62('c');
                r = a.link.name + b.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n3: ' + r;
        }
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                kept.link.link = null;
                r = '' + (kept.link == null);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n4: ' + r;
        }
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                kept.link.link.count = 5;
                kept.link.count++;
                r = '' + kept.count + kept.link.count;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n5: ' + r;
        }
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                kept.turn(new Knot62('fresh'));
                r = kept.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n6: ' + r;
        }
        {
            String r;
            try {
                Knot62 kept = new Knot62('kept');
                kept.link = kept;
                kept.deep(new Knot62('fresh'));
                r = kept.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n7: ' + r;
        }
        {
            String r;
            try {
                Knot62 a = new Knot62('a');
                Knot62 b = new Knot62('b');
                a.link = b;
                b.link = a;
                a.many.add(a);
                a.many[0].link.link = new Knot62('c');
                r = a.link.name + b.link.name;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\n8: ' + r;
        }
        System.assert(false, rows);
    }
}
