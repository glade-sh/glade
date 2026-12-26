@IsTest
private class TwoT {
    @IsTest
    static void staticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterDecimal() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.d++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.d--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.d;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.d;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.d += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.d -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.d = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.d + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterAutoProperty() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.auto++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.auto--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.auto;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.auto;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.auto += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.auto -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.auto = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.auto + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterRecordField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.record.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.record.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterFieldField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.next.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.next.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.next.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.next.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.next.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.next.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.next.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.next.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterAutoField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.nextAuto.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.nextAuto.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.nextAuto.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.nextAuto.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.nextAuto.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.nextAuto.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.nextAuto.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.nextAuto.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterElementField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.many[0].n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.many[0].n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.many[0].n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.many[0].n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.many[0].n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.many[0].n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.many[0].n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.many[0].n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterMapField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.named.get('k').n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.named.get('k').n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.named.get('k').n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.named.get('k').n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.named.get('k').n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.named.get('k').n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.named.get('k').n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.named.get('k').n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterMethodField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.self().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.self().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.self().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.self().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.self().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.self().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.self().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterTwice() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void castGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ((Two) Two.one).n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ((Two) Two.one).n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++((Two) Two.one).n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --((Two) Two.one).n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ((Two) Two.one).n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ((Two) Two.one).n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ((Two) Two.one).n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void parenthesesGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                (Two.one).n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                (Two.one).n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++(Two.one).n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --(Two.one).n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                (Two.one).n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                (Two.one).n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                (Two.one).n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void methodField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void methodGetterField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void methodProperty() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void autoStaticField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.autoStatic.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.autoStatic.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.autoStatic.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.autoStatic.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.autoStatic.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.autoStatic.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.autoStatic.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void lazyField() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.lazy.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.lazy.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.lazy.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.lazy.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.lazy.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.lazy.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + '' + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.lazy.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + '' + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void number() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void numberAuto() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.numberAuto++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.numberAuto--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.numberAuto;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.numberAuto;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.numberAuto += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.numberAuto -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.numberAuto = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.numberAuto + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownNumber() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                --t.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedStaticGetter() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedStaticGetter6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedOwnGetter() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnGetter6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void thisOwnGetter() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnGetter6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedNumber() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.unqualifiedNumber6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedOwnNumber() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.unqualifiedOwnNumber6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void thisOwnNumber() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber0();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber1();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber2();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber3();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber4();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber5();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                t.thisOwnNumber6();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + t.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void texts() {
        String rows = 'ROWS';
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.text += 'b';
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\none.text += text: ' + r + ' ' + Two.kept.text + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.record.Name += 'b';
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\none.record.Name += text: ' + r + ' ' + Two.kept.record.Name + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.Name += 'b';
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nrow.Name += text: ' + r + ' ' + Two.kept.record.Name + ' [' + log + ']';
        }
        {
            Two.start('same');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().text += 'b';
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\ngetOne().text += text: ' + r + ' ' + Two.kept.text + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshMethodField() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void freshNumber() {
        String rows = 'ROWS';
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('fresh');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomMethodField() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void boomNumber() {
        String rows = 'ROWS';
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('boom');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstMethodField() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void firstNumber() {
        String rows = 'ROWS';
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('first');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondMethodField() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void secondNumber() {
        String rows = 'ROWS';
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('second');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneMethodField() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void noneNumber() {
        String rows = 'ROWS';
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('none');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondStaticGetterField() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondOwnGetterField() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --t.own.n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                t.own.n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondRecordGetterField() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.row.NumberOfEmployees;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.row.NumberOfEmployees = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.record.NumberOfEmployees + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondStaticGetterElement() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0]--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.numbers[0];
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.numbers[0] = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.numbers + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondStaticGetterProperty() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.one.ownAmount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.one.ownAmount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondMethodField() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.getOne().n;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.getOne().n = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullSecondNumber() {
        String rows = 'ROWS';
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount++;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx++: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount--;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx--: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                ++Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                --Two.amount;
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\n--x: ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount += Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount -= Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        {
            Two.start('nullSecond');
            Two t = new Two();
            String r = 'done';
            try {
                Two.amount = Two.value();
            } catch (Exception e) {
                r = Two.said(e);
            }
            String log = Two.log.trim();
            rows += '\nx = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
        }
        System.assert(false, rows);
    }
}
