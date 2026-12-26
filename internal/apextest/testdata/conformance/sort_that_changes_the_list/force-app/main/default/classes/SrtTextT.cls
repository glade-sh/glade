@IsTest
private class SrtTextT {
    @IsTest
    static void three() {
        String rows = 'ROWS';
        rows += '\nnone: ' + SrtText.run(3, 'none', 1);
        rows += '\nclear: ' + SrtText.run(3, 'clear', 1);
        rows += '\nremoveFirst: ' + SrtText.run(3, 'removeFirst', 1);
        rows += '\nremoveLast: ' + SrtText.run(3, 'removeLast', 1);
        rows += '\nadd: ' + SrtText.run(3, 'add', 1);
        rows += '\naddFirst: ' + SrtText.run(3, 'addFirst', 1);
        rows += '\naddAll: ' + SrtText.run(3, 'addAll', 1);
        rows += '\nsetFirst: ' + SrtText.run(3, 'setFirst', 1);
        rows += '\nelementLast: ' + SrtText.run(3, 'elementLast', 1);
        rows += '\nsortAgain: ' + SrtText.run(3, 'sortAgain', 1);
        rows += '\nnewList: ' + SrtText.run(3, 'newList', 1);
        rows += '\nfails: ' + SrtText.run(3, 'fails', 1);
        System.assert(false, rows);
    }
    @IsTest
    static void threeAtTheSecondCall() {
        String rows = 'ROWS';
        rows += '\nnone: ' + SrtText.run(3, 'none', 2);
        rows += '\nclear: ' + SrtText.run(3, 'clear', 2);
        rows += '\nremoveFirst: ' + SrtText.run(3, 'removeFirst', 2);
        rows += '\nremoveLast: ' + SrtText.run(3, 'removeLast', 2);
        rows += '\nadd: ' + SrtText.run(3, 'add', 2);
        rows += '\naddFirst: ' + SrtText.run(3, 'addFirst', 2);
        rows += '\naddAll: ' + SrtText.run(3, 'addAll', 2);
        rows += '\nsetFirst: ' + SrtText.run(3, 'setFirst', 2);
        rows += '\nelementLast: ' + SrtText.run(3, 'elementLast', 2);
        rows += '\nsortAgain: ' + SrtText.run(3, 'sortAgain', 2);
        rows += '\nnewList: ' + SrtText.run(3, 'newList', 2);
        rows += '\nfails: ' + SrtText.run(3, 'fails', 2);
        System.assert(false, rows);
    }
    @IsTest
    static void fortyNoneAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'none', 1));
    }
    @IsTest
    static void fortyNoneAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'none', 50));
    }
    @IsTest
    static void fortyClearAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'clear', 1));
    }
    @IsTest
    static void fortyClearAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'clear', 50));
    }
    @IsTest
    static void fortyRemoveFirstAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'removeFirst', 1));
    }
    @IsTest
    static void fortyRemoveFirstAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'removeFirst', 50));
    }
    @IsTest
    static void fortyRemoveLastAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'removeLast', 1));
    }
    @IsTest
    static void fortyRemoveLastAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'removeLast', 50));
    }
    @IsTest
    static void fortyAddAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'add', 1));
    }
    @IsTest
    static void fortyAddAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'add', 50));
    }
    @IsTest
    static void fortyAddFirstAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'addFirst', 1));
    }
    @IsTest
    static void fortyAddFirstAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'addFirst', 50));
    }
    @IsTest
    static void fortyAddAllAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'addAll', 1));
    }
    @IsTest
    static void fortyAddAllAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'addAll', 50));
    }
    @IsTest
    static void fortySetFirstAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'setFirst', 1));
    }
    @IsTest
    static void fortySetFirstAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'setFirst', 50));
    }
    @IsTest
    static void fortyElementLastAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'elementLast', 1));
    }
    @IsTest
    static void fortyElementLastAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'elementLast', 50));
    }
    @IsTest
    static void fortySortAgainAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'sortAgain', 1));
    }
    @IsTest
    static void fortySortAgainAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'sortAgain', 50));
    }
    @IsTest
    static void fortyNewListAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'newList', 1));
    }
    @IsTest
    static void fortyNewListAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'newList', 50));
    }
    @IsTest
    static void fortyFailsAt1() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'fails', 1));
    }
    @IsTest
    static void fortyFailsAt50() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(40, 'fails', 50));
    }
    @IsTest
    static void clear2() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(2, 'clear', 1));
    }
    @IsTest
    static void clear4() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(4, 'clear', 1));
    }
    @IsTest
    static void clear6() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(6, 'clear', 1));
    }
    @IsTest
    static void clear7() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(7, 'clear', 1));
    }
    @IsTest
    static void clear8() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(8, 'clear', 1));
    }
    @IsTest
    static void clear10() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(10, 'clear', 1));
    }
    @IsTest
    static void clear16() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(16, 'clear', 1));
    }
    @IsTest
    static void clear17() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(17, 'clear', 1));
    }
    @IsTest
    static void clear24() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(24, 'clear', 1));
    }
    @IsTest
    static void clear32() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(32, 'clear', 1));
    }
    @IsTest
    static void clear33() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(33, 'clear', 1));
    }
    @IsTest
    static void remove4() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(4, 'removeFirst', 1));
    }
    @IsTest
    static void add4() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(4, 'add', 1));
    }
    @IsTest
    static void remove7() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(7, 'removeFirst', 1));
    }
    @IsTest
    static void add7() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(7, 'add', 1));
    }
    @IsTest
    static void remove16() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(16, 'removeFirst', 1));
    }
    @IsTest
    static void add16() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(16, 'add', 1));
    }
    @IsTest
    static void remove33() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(33, 'removeFirst', 1));
    }
    @IsTest
    static void add33() {
        System.assert(false, 'ROWS\nresult: ' + SrtText.run(33, 'add', 1));
    }
    @IsTest
    static void order() {
        String rows = 'ROWS';
        for (Integer n : new List<Integer>{ 1, 2, 3, 5, 9 }) {
            rows += '\n' + n + ': ' + SrtText.order(n);
        }
        System.assert(false, rows);
    }
}
