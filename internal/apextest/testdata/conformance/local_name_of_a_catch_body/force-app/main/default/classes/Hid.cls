public virtual class Hid {
    public static String tag = 'static';
    public static Integer count = 100;
    public static String prop { get; set; }
    static { prop = 'property'; }
    public static String trail = '';
    public String own = 'field';
    public String ownProp { get; set; }
    public List<String> rows = new List<String>{ 'field' };
    public Hid() {
        ownProp = 'own property';
    }
    public static void fail(String text) {
        throw new IllegalArgumentException(text);
    }
    public static String read() {
        return tag;
    }
    public static String kept() {
        return ' | tag ' + tag + ', count ' + count + ', prop ' + prop;
    }
    public String ownKept() {
        return ' | own ' + own + ', ownProp ' + ownProp + ', rows ' + rows;
    }
    public static String record = 'static record';
    static String parameter(String tag) {
        trail += tag + ' ' + Hid.tag + ' ';
        tag = 'changed';
        return tag;
    }
    static void parameterFails(String tag) {
        tag = 'changed';
        fail(tag);
    }
    static String returned() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            return tag;
        } finally {
            trail += tag + ' ';
        }
        return 'none';
    }
    public static void afterwards() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            trail += tag + ' ';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void noException() {
        try {
            trail += 'fine ';
        } catch (Exception e) {
            String tag = 'local';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void bodyFails() {
        try {
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local';
                fail('b');
            } finally {
                trail += tag + ' ';
            }
        } catch (Exception e) {
            trail += e.getMessage() + ' ' + tag + ' ';
        }
        trail += tag;
    }
    public static void bodyThrows() {
        try {
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local';
                throw new IllegalArgumentException('b');
            } finally {
                trail += tag + ' ';
            }
        } catch (Exception e) {
            trail += e.getMessage() + ' ' + tag + ' ';
        }
        trail += tag;
    }
    public static void bodyThrowsNoFinally() {
        try {
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local';
                throw new IllegalArgumentException('b');
            }
        } catch (Exception e) {
            trail += e.getMessage() + ' ' + tag + ' ';
        }
        trail += tag;
    }
    public static void number() {
        try {
            fail('a');
        } catch (Exception e) {
            Integer count = 5;
            count++;
            trail += count + ' ';
        } finally {
            count++;
            trail += count + ' ';
        }
        count++;
        trail += count;
    }
    public static void written() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
        } finally {
            tag = 'finally';
        }
        trail += tag + ' ';
        tag += ' after';
        trail += tag;
    }
    public static void writtenAfter() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
        }
        tag = 'after';
        trail += tag;
    }
    public static void writtenInTheBody() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            tag = 'changed';
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void staticProperty() {
        try {
            fail('a');
        } catch (Exception e) {
            String prop = 'local';
        } finally {
            trail += prop + ' ';
            prop = 'finally';
        }
        trail += prop;
    }
    public static void qualified() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            trail += Hid.tag + ' ' + tag + ' ';
        } finally {
            trail += Hid.tag + ' ';
        }
        trail += Hid.tag;
    }
    public static void newLocalAfter() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
        }
        String tag = 'second';
        trail += tag;
    }
    public static void localInFinally() {
        try {
            fail('a');
        } catch (Exception e) {
            trail += tag + ' ';
        } finally {
            String tag = 'local';
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void inBothBodies() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'catch';
            trail += tag + ' ';
        } finally {
            String tag = 'finally';
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void twoStatements() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
        }
        try {
            fail('b');
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void nestedCatch() {
        try {
            fail('a');
        } catch (Exception e) {
            try {
                fail('b');
            } catch (Exception other) {
                String tag = 'local';
            }
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void inALoop() {
        for (Integer i = 0; i < 3; i++) {
            trail += tag + ' ';
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local' + i;
            }
        }
        trail += tag;
    }
    public static void continued() {
        for (Integer i = 0; i < 2; i++) {
            trail += tag + ' ';
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local' + i;
                continue;
            }
        }
        trail += tag;
    }
    public static void broken() {
        while (true) {
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local';
                break;
            }
        }
        trail += tag;
    }
    public static void nameOfTheException() {
        try {
            fail('a');
        } catch (Exception tag) {
            trail += tag.getMessage() + ' ';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void calledMethod() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            trail += read() + ' ';
        } finally {
            trail += read() + ' ';
        }
        trail += read();
    }
    public static void returnInTheBody() {
        trail += returned() + ' ';
        trail += tag;
    }
    public static void tryBody() {
        try {
            String tag = 'local';
            fail('a');
        } catch (Exception e) {
            trail += tag + ' ';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void ifBlock() {
        if (count == 100) {
            String tag = 'local';
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void ifBlockFails() {
        try {
            if (count == 100) {
                String tag = 'local';
                fail('a');
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void ifBlockInTheBody() {
        try {
            fail('a');
        } catch (Exception e) {
            if (count == 100) {
                String tag = 'local';
            }
            trail += tag + ' ';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void plainBlock() {
        {
            String tag = 'local';
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void forVariable() {
        for (Integer count = 0; count < 2; count++) {
            trail += count + ' ';
        }
        trail += count;
    }
    public static void forEachVariable() {
        for (String tag : new List<String>{ 'x', 'y' }) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void forBody() {
        for (Integer i = 0; i < 2; i++) {
            trail += tag + ' ';
            String tag2 = tag;
        }
        for (Integer i = 0; i < 1; i++) {
            String tag = 'local';
        }
        trail += tag;
    }
    public static void whileBody() {
        Integer i = 0;
        while (i < 1) {
            String tag = 'local';
            i++;
        }
        do {
            String tag = 'local';
            i++;
        } while (i < 2);
        trail += tag;
    }
    public static void switchBlock() {
        switch on count {
            when 100 {
                String tag = 'local';
                trail += tag + ' ';
            }
            when else {
                trail += 'else ';
            }
        }
        trail += tag;
    }
    public static void switchBlockFails() {
        try {
            switch on count {
                when 100 {
                    String tag = 'local';
                    fail('a');
                }
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void loopBodyFails() {
        try {
            for (Integer i = 0; i < 2; i++) {
                String tag = 'local';
                fail('a');
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void secondCatch() {
        try {
            fail('a');
        } catch (NullPointerException n) {
            String tag = 'null';
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void parameter() {
        trail += parameter('given') + ' ';
        trail += tag;
    }
    public static void parameterInAFailingMethod() {
        try {
            parameterFails('given');
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void finallyBodyFails() {
        try {
            try {
                trail += tag + ' ';
            } finally {
                String tag = 'local';
                fail('a');
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void whileBodyFails() {
        try {
            while (count == 100) {
                String tag = 'local';
                fail('a');
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void doBodyFails() {
        try {
            do {
                String tag = 'local';
                fail('a');
            } while (count == 100);
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void doCondition() {
        Integer i = 0;
        do {
            Integer count = 5;
            i++;
        } while (count == 100 && i < 3);
        trail += i + ' ' + count;
    }
    public static void forVariableFails() {
        try {
            for (Integer count = 0; count < 2; count++) {
                fail('a');
            }
        } catch (Exception e) {
            trail += count + ' ';
            count++;
        }
        trail += count;
    }
    public static void forEachVariableFails() {
        try {
            for (String tag : new List<String>{ 'x', 'y' }) {
                fail('a');
            }
        } catch (Exception e) {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public static void forEachBreak() {
        for (String tag : new List<String>{ 'x', 'y' }) {
            break;
        }
        trail += tag;
    }
    public static void switchElse() {
        switch on count {
            when 1 {
                trail += 'one ';
            }
            when else {
                String tag = 'local';
                trail += tag + ' ';
            }
        }
        trail += tag;
    }
    public static void switchRecordVariable() {
        SObject row = new Account(Name = 'named');
        switch on row {
            when Account record {
                trail += record.Name + ' ';
                record = null;
            }
        }
        trail += record;
    }
    public static void numberInAllBlocks() {
        try {
            Integer count = 1;
            count++;
            fail('a');
        } catch (Exception e) {
            Integer count = 5;
            count++;
        } finally {
            Integer count = 9;
            count++;
        }
        count++;
        trail += count;
    }
    public static void bodyThrowsNumber() {
        try {
            try {
                fail('a');
            } catch (Exception e) {
                Integer count = 5;
                throw new IllegalArgumentException('b');
            } finally {
                count++;
            }
        } catch (Exception e) {
            count++;
            trail += count + ' ';
        }
        count++;
        trail += count;
    }
    public void field() {
        try {
            fail('a');
        } catch (Exception e) {
            String own = 'local';
            trail += own + ' ' + this.own + ' ';
        } finally {
            trail += own + ' ';
            own = 'cleaned';
        }
        trail += own;
    }
    public void fieldAfter() {
        try {
            fail('a');
        } catch (Exception e) {
            String own = 'local';
        }
        trail += own + ' ';
        own = 'after';
        trail += own;
    }
    public void fieldBodyThrows() {
        try {
            try {
                fail('a');
            } catch (Exception e) {
                String own = 'local';
                throw new IllegalArgumentException('b');
            } finally {
                trail += own + ' ';
                own = 'cleaned';
            }
        } catch (Exception e) {
            trail += own + ' ';
        }
        trail += own;
    }
    public void ownProperty() {
        try {
            fail('a');
        } catch (Exception e) {
            String ownProp = 'local';
        } finally {
            trail += ownProp + ' ';
            ownProp = 'cleaned';
        }
        trail += ownProp;
    }
    public void fieldList() {
        try {
            fail('a');
        } catch (Exception e) {
            List<String> rows = new List<String>{ 'local' };
            rows.add('x');
        } finally {
            rows.add('y');
        }
        trail += rows;
    }
    public void staticFromInstance() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
    public class Within {
        public void ofTheOuterClass() {
            try {
                fail('a');
            } catch (Exception e) {
                String tag = 'local';
                trail += tag + ' ';
            } finally {
                trail += tag + ' ';
            }
            trail += tag;
        }
    }
}
