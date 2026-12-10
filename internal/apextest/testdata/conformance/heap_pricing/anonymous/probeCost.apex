        Integer first = 0, second = 0, third = 0;
        first = Limits.getHeapSize();
        second = Limits.getHeapSize();
        third = Limits.getHeapSize();
        System.assert(false, 'HEAP|' + (second - first) + '|' + (third - second));
