public class NRvHeap {
    public static void run(Integer probe, String route) {
        if (probe == 1) {
            for (Integer n = 1; n <= 1025; n++) {
                shared(n, route);
            }
            shared(2048, route);
            shared(4096, route);
        } else if (probe == 2) {
            equalContent(true, route);
            equalContent(false, route);
        } else if (probe == 3) {
            substring(route);
        } else if (probe == 4) {
            staticRoots(route);
        }
    }

    private static void shared(Integer n, String route) {
        String whole = 'x'.repeat(n);
        String a;
        String b;
        List<String> container = new List<String>{null};
        Integer baseline = 0;
        Integer aliased = 0;
        Integer cleared = 0;
        Integer distinct = 0;
        Limits.getHeapSize();
        baseline = Limits.getHeapSize();
        a = whole;
        b = whole;
        container[0] = whole;
        aliased = Limits.getHeapSize();
        System.assert(a == whole && b == whole && container[0] == whole);
        a = null;
        b = null;
        container[0] = null;
        cleared = Limits.getHeapSize();
        a = 'a'.repeat(n);
        b = 'b'.repeat(n);
        container[0] = 'c'.repeat(n);
        distinct = Limits.getHeapSize();
        System.assert(a != whole && b != whole && container[0] != whole);
        System.assert(a != b && a != container[0] && b != container[0]);
        System.debug(LoggingLevel.ERROR, 'INT6|heap-share|' + route + '|n=' + n
            + '|aliases=' + (aliased - baseline) + '|clear=' + (cleared - baseline)
            + '|distinct=' + (distinct - cleared));
    }

    private static void equalContent(Boolean same, String route) {
        Integer n = 4096;
        String left = 'x'.repeat(n);
        String right;
        Integer baseline = 0;
        Integer used = 0;
        Limits.getHeapSize();
        baseline = Limits.getHeapSize();
        if (same) {
            right = 'x'.repeat(n);
        } else {
            right = 'y'.repeat(n);
        }
        used = Limits.getHeapSize();
        System.assertEquals(n, left.length());
        System.assertEquals(n, right.length());
        System.assertEquals(same, left == right);
        System.debug(LoggingLevel.ERROR, 'INT6|heap-equal|' + route + '|same=' + same
            + '|growth=' + (used - baseline));
    }

    private static void substring(String route) {
        Integer n = 1024;
        String whole = 'x'.repeat(4096);
        String head;
        Integer baseline = 0;
        Integer aliasUsed = 0;
        Integer headBase = 0;
        Integer headUsed = 0;
        Integer distinctBase = 0;
        Integer distinctUsed = 0;
        Limits.getHeapSize();
        baseline = Limits.getHeapSize();
        head = whole;
        aliasUsed = Limits.getHeapSize();
        System.assertEquals(4096, head.length());
        head = null;
        headBase = Limits.getHeapSize();
        head = whole.substring(0, n);
        headUsed = Limits.getHeapSize();
        System.assertEquals(n, head.length());
        System.assert(whole.startsWith(head));
        head = null;
        distinctBase = Limits.getHeapSize();
        head = 'y'.repeat(n);
        distinctUsed = Limits.getHeapSize();
        System.assertEquals(n, head.length());
        System.assertEquals(4096, whole.length());
        System.assert(!whole.startsWith(head));
        System.debug(LoggingLevel.ERROR, 'INT6|heap-substring|' + route
            + '|alias=' + (aliasUsed - baseline) + '|head=' + (headUsed - headBase)
            + '|distinct=' + (distinctUsed - distinctBase));
    }

    private static String held;

    private static void staticRoots(String route) {
        held = 'x'.repeat(4096);
        String local;
        List<String> container = new List<String>{null};
        Integer baseline = 0;
        Integer localUsed = 0;
        Integer slotBase = 0;
        Integer slotUsed = 0;
        Integer distinctBase = 0;
        Integer distinctUsed = 0;
        Limits.getHeapSize();
        baseline = Limits.getHeapSize();
        local = held;
        localUsed = Limits.getHeapSize();
        System.assertEquals(held, local);
        local = null;
        slotBase = Limits.getHeapSize();
        container[0] = held;
        slotUsed = Limits.getHeapSize();
        System.assertEquals(held, container[0]);
        container[0] = null;
        distinctBase = Limits.getHeapSize();
        local = 'y'.repeat(4096);
        container[0] = 'z'.repeat(4096);
        distinctUsed = Limits.getHeapSize();
        System.assert(held != local && held != container[0] && local != container[0]);
        held = null;
        System.debug(LoggingLevel.ERROR, 'INT6|heap-static|' + route
            + '|local=' + (localUsed - baseline) + '|element=' + (slotUsed - slotBase)
            + '|distinct=' + (distinctUsed - distinctBase));
    }

    public static void enqueue(Integer probe) {
        futureRoute(probe);
        System.enqueueJob(new QueueRoute(probe));
        if (probe <= 2) {
            Database.executeBatch(new BatchRoute(probe), 1);
            Datetime fireTime = Datetime.now().addMinutes(2);
            String cron = fireTime.format('s m H d M') + ' ? ' + fireTime.format('yyyy');
            System.schedule('NRvHeap-' + fireTime.getTime(), cron, new ScheduleRoute(probe));
        }
    }

    @future
    public static void futureRoute(Integer probe) {
        run(probe, 'future');
    }

    public class QueueRoute implements Queueable {
        private Integer probe;
        public QueueRoute(Integer probe) {
            this.probe = probe;
        }
        public void execute(QueueableContext ctx) {
            run(probe, 'queueable');
        }
    }

    public class BatchRoute implements Database.Batchable<Integer> {
        private Integer probe;
        public BatchRoute(Integer probe) {
            this.probe = probe;
        }
        public Iterable<Integer> start(Database.BatchableContext ctx) {
            run(probe, 'batch-start');
            return new List<Integer>{1};
        }
        public void execute(Database.BatchableContext ctx, List<Integer> scope) {
            run(probe, 'batch-execute');
        }
        public void finish(Database.BatchableContext ctx) {
            run(probe, 'batch-finish');
        }
    }

    public class ScheduleRoute implements Schedulable {
        private Integer probe;
        public ScheduleRoute(Integer probe) {
            this.probe = probe;
        }
        public void execute(SchedulableContext ctx) {
            run(probe, 'scheduled');
        }
    }
}
