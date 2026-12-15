@IsTest private class MathAllocation67 {
    @IsTest static void baseline() {
        Integer before = Limits.getHeapSize();
        Integer value = 1;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void modulo() {
        Integer before = Limits.getHeapSize();
        Integer value = Math.mod(3, 2);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void absolute() {
        Integer before = Limits.getHeapSize();
        Integer value = Math.abs(-1);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void qualified() {
        Integer before = Limits.getHeapSize();
        Integer value = System.Math.max(1, 0);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void warmModulo() {
        Integer warm = Math.mod(5, 2);
        Integer before = Limits.getHeapSize();
        Integer value = Math.mod(3, 2);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void warmOtherMethod() {
        Integer warm = Math.abs(-1);
        Integer before = Limits.getHeapSize();
        Integer value = Math.mod(3, 2);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void loopControl() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
    @IsTest static void emptyLoop() {
        Integer before = Limits.getHeapSize();
        for (Integer i = 0; i < 0; i++) {}
        Integer after = Limits.getHeapSize();
        System.assert(false, 'DELTA|' + (after - before));
    }
}
