@IsTest
private class HeapPricingTest {
    private class Pair {
        Integer quantity;
        String text;
    }

    @IsTest static void probeCost() {
        Integer first = 0, second = 0, third = 0;
        first = Limits.getHeapSize();
        second = Limits.getHeapSize();
        third = Limits.getHeapSize();
        System.assert(false, 'HEAP|' + (second - first) + '|' + (third - second));
    }

    @IsTest static void spans() {
        String whole = 'x'.repeat(4096);
        Integer a = 0, b = 0, c = 0, d = 0;
        Limits.getHeapSize();
        a = Limits.getHeapSize();
        String alias = whole;
        b = Limits.getHeapSize();
        String prefix = whole.substring(0, 1024);
        c = Limits.getHeapSize();
        String other = 'y'.repeat(1024);
        d = Limits.getHeapSize();
        System.assertEquals(10240, whole.length() + alias.length() + prefix.length() + other.length());
        System.assert(false, 'HEAP|' + (b - a) + '|' + (c - b) + '|' + (d - c));
    }

    @IsTest static void scalarCosts() {
        Integer a = 0, b = 0, c = 0, d = 0, e = 0, f = 0, g = 0, h = 0;
        Limits.getHeapSize();
        a = Limits.getHeapSize();
        Integer missing;
        b = Limits.getHeapSize();
        Integer quantity = 123;
        c = Limits.getHeapSize();
        Long wide = 456L;
        d = Limits.getHeapSize();
        Double floating = 2.5;
        e = Limits.getHeapSize();
        Decimal precise = 1.25;
        f = Limits.getHeapSize();
        Boolean enabled = true;
        g = Limits.getHeapSize();
        String word = 'abcde';
        h = Limits.getHeapSize();
        System.assert(missing == null && quantity == 123 && wide == 456 && floating == 2.5 && precise == 1.25 && enabled && word.length() == 5);
        System.assert(false, 'HEAP|' + (b - a) + '|' + (c - b) + '|' + (d - c) + '|' + (e - d) + '|' + (f - e) + '|' + (g - f) + '|' + (h - g));
    }

    @IsTest static void collectionCosts() {
        Integer a = 0, b = 0, c = 0, d = 0, e = 0, f = 0, g = 0;
        Limits.getHeapSize();
        a = Limits.getHeapSize();
        List<Integer> items = new List<Integer>();
        b = Limits.getHeapSize();
        items.add(123);
        c = Limits.getHeapSize();
        Set<Integer> uniqueItems = new Set<Integer>();
        d = Limits.getHeapSize();
        uniqueItems.add(456);
        e = Limits.getHeapSize();
        Map<String, Integer> keyed = new Map<String, Integer>();
        f = Limits.getHeapSize();
        keyed.put('ab', 789);
        g = Limits.getHeapSize();
        System.assertEquals(3, items.size() + uniqueItems.size() + keyed.size());
        System.assert(false, 'HEAP|' + (b - a) + '|' + (c - b) + '|' + (d - c) + '|' + (e - d) + '|' + (f - e) + '|' + (g - f));
    }

    @IsTest static void objectCosts() {
        Integer a = 0, b = 0, c = 0, d = 0, e = 0, f = 0;
        Pair warm = new Pair();
        Account warmRecord = new Account(Name = 'warm');
        Limits.getHeapSize();
        a = Limits.getHeapSize();
        Pair value = new Pair();
        b = Limits.getHeapSize();
        value.quantity = 123;
        c = Limits.getHeapSize();
        value.text = 'pq';
        d = Limits.getHeapSize();
        Account record = new Account();
        e = Limits.getHeapSize();
        record.Name = 'abc';
        f = Limits.getHeapSize();
        System.assert(warm != null && warmRecord != null && value.quantity == 123 && value.text.length() == 2 && record.Name.length() == 3);
        System.assert(false, 'HEAP|' + (b - a) + '|' + (c - b) + '|' + (d - c) + '|' + (e - d) + '|' + (f - e));
    }

    private class HeapJob implements Queueable {
        public void execute(QueueableContext context) {
            Integer sample = Limits.getHeapSize();
            System.assert(false, 'HEAP|' + sample);
        }
    }

    private static void deliver() {
        Test.stopTest();
    }

    @IsTest static void directDelivery() {
        Test.startTest();
        System.enqueueJob(new HeapJob());
        Test.stopTest();
    }

    @IsTest static void nestedDelivery() {
        Test.startTest();
        System.enqueueJob(new HeapJob());
        deliver();
    }
}
