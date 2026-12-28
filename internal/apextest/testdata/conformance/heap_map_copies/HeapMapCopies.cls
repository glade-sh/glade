@IsTest
private class HeapMapCopies {
    @IsTest static void emptyCaseXXXX() {

        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void keys0len3XXXX() {
        Map<String, Integer> m = new Map<String, Integer>{};
        Integer before = Limits.getHeapSize();
        List<String> keys = new List<String>(m.keySet());
        Integer h1 = Limits.getHeapSize();
        keys = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void keys1len3XXXX() {
        Map<String, Integer> m = new Map<String, Integer>{'aaa' => 1};
        Integer before = Limits.getHeapSize();
        List<String> keys = new List<String>(m.keySet());
        Integer h1 = Limits.getHeapSize();
        keys = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void keys1len30XXX() {
        Map<String, Integer> m = new Map<String, Integer>{'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' => 1};
        Integer before = Limits.getHeapSize();
        List<String> keys = new List<String>(m.keySet());
        Integer h1 = Limits.getHeapSize();
        keys = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void keys2len3XXXX() {
        Map<String, Integer> m = new Map<String, Integer>{'aaa' => 1, 'bbb' => 2};
        Integer before = Limits.getHeapSize();
        List<String> keys = new List<String>(m.keySet());
        Integer h1 = Limits.getHeapSize();
        keys = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void keys2len30XXX() {
        Map<String, Integer> m = new Map<String, Integer>{'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' => 1, 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbb' => 2};
        Integer before = Limits.getHeapSize();
        List<String> keys = new List<String>(m.keySet());
        Integer h1 = Limits.getHeapSize();
        keys = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void objectClonemX() {
        Map<String, Object> m = new Map<String, Object>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Object> c = m.clone();
        Integer h1 = Limits.getHeapSize();
        m.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void objectClonecX() {
        Map<String, Object> m = new Map<String, Object>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Object> c = m.clone();
        Integer h1 = Limits.getHeapSize();
        c.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void objectCopymXX() {
        Map<String, Object> m = new Map<String, Object>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Object> c = new Map<String, Object>(m);
        Integer h1 = Limits.getHeapSize();
        m.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void objectCopycXX() {
        Map<String, Object> m = new Map<String, Object>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Object> c = new Map<String, Object>(m);
        Integer h1 = Limits.getHeapSize();
        c.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void integerClonem() {
        Map<String, Integer> m = new Map<String, Integer>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Integer> c = m.clone();
        Integer h1 = Limits.getHeapSize();
        m.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void integerClonec() {
        Map<String, Integer> m = new Map<String, Integer>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Integer> c = m.clone();
        Integer h1 = Limits.getHeapSize();
        c.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void integerCopymX() {
        Map<String, Integer> m = new Map<String, Integer>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Integer> c = new Map<String, Integer>(m);
        Integer h1 = Limits.getHeapSize();
        m.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void integerCopycX() {
        Map<String, Integer> m = new Map<String, Integer>{'abc' => 5};
        Integer before = Limits.getHeapSize();
        Map<String, Integer> c = new Map<String, Integer>(m);
        Integer h1 = Limits.getHeapSize();
        c.put('abc', 6);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + m.get('abc') + '|' + c.get('abc'));
    }

    @IsTest static void passCheckXXXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);




    }
}
