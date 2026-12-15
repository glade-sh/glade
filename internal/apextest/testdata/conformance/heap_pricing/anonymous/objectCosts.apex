class Pair { Integer quantity; String text; }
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
