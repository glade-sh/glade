@IsTest
private class HeapTimingTest {
    @IsTest static void methodBelow() {
        HeapTimingProbe.configure('methodBelow', 9, 500000);
        HeapTimingProbe.immediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodOverSix() {
        HeapTimingProbe.configure('methodOverSix', 9, 1250000);
        HeapTimingProbe.immediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodOverReported() {
        HeapTimingProbe.configure('methodOverReported', 17, 1250000);
        HeapTimingProbe.immediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodOverHard() {
        HeapTimingProbe.configure('methodOverHard', 102, 1500000);
        HeapTimingProbe.immediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void staticInitBelow() {
        HeapTimingProbe.configure('staticInitBelow', 9, 500000);
        System.assertEquals(0, HeapTimingStatic.remaining);
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void staticInitOverSix() {
        HeapTimingProbe.configure('staticInitOverSix', 9, 1250000);
        System.assertEquals(0, HeapTimingStatic.remaining);
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void staticInitOverReported() {
        HeapTimingProbe.configure('staticInitOverReported', 17, 1250000);
        System.assertEquals(0, HeapTimingStatic.remaining);
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void staticInitOverHard() {
        HeapTimingProbe.configure('staticInitOverHard', 102, 1500000);
        System.assertEquals(0, HeapTimingStatic.remaining);
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopBodyBelow() {
        HeapTimingProbe.configure('loopBodyBelow', 9, 500000);
        HeapTimingProbe.loopImmediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopBodyOverSix() {
        HeapTimingProbe.configure('loopBodyOverSix', 9, 1250000);
        HeapTimingProbe.loopImmediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopBodyOverReported() {
        HeapTimingProbe.configure('loopBodyOverReported', 17, 1250000);
        HeapTimingProbe.loopImmediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopBodyOverHard() {
        HeapTimingProbe.configure('loopBodyOverHard', 102, 1500000);
        HeapTimingProbe.loopImmediate();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void constructorBelow() {
        HeapTimingProbe.configure('constructorBelow', 9, 500000);
        HeapTimingProbe probe = new HeapTimingProbe();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void constructorOverSix() {
        HeapTimingProbe.configure('constructorOverSix', 9, 1250000);
        HeapTimingProbe probe = new HeapTimingProbe();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void constructorOverReported() {
        HeapTimingProbe.configure('constructorOverReported', 17, 1250000);
        HeapTimingProbe probe = new HeapTimingProbe();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void constructorOverHard() {
        HeapTimingProbe.configure('constructorOverHard', 102, 1500000);
        HeapTimingProbe probe = new HeapTimingProbe();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void sampleBelow() {
        HeapTimingProbe.configure('sampleBelow', 9, 500000);
        HeapTimingProbe.sampled();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void sampleOverSix() {
        HeapTimingProbe.configure('sampleOverSix', 9, 1250000);
        HeapTimingProbe.sampled();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void sampleOverReported() {
        HeapTimingProbe.configure('sampleOverReported', 17, 1250000);
        HeapTimingProbe.sampled();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void sampleNearHard() {
        HeapTimingProbe.configure('sampleNearHard', 102, 600000);
        HeapTimingProbe.sampled();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void sampleOverHard() {
        HeapTimingProbe.configure('sampleOverHard', 102, 1500000);
        HeapTimingProbe.sampled();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopEdgeBelow() {
        HeapTimingProbe.configure('loopEdgeBelow', 9, 500000);
        HeapTimingProbe.loopEdge();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopEdgeOverReported() {
        HeapTimingProbe.configure('loopEdgeOverReported', 17, 1250000);
        HeapTimingProbe.loopEdge();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopEdgeNearHard() {
        HeapTimingProbe.configure('loopEdgeNearHard', 102, 600000);
        HeapTimingProbe.loopEdge();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void loopEdgeOverHard() {
        HeapTimingProbe.configure('loopEdgeOverHard', 102, 1500000);
        HeapTimingProbe.loopEdge();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void queryBelow() {
        HeapTimingProbe.configure('queryBelow', 9, 500000);
        HeapTimingProbe.queryWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void queryOverReported() {
        HeapTimingProbe.configure('queryOverReported', 17, 1250000);
        HeapTimingProbe.queryWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void queryNearHard() {
        HeapTimingProbe.configure('queryNearHard', 102, 600000);
        HeapTimingProbe.queryWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void queryOverHard() {
        HeapTimingProbe.configure('queryOverHard', 102, 1500000);
        HeapTimingProbe.queryWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void dmlBelow() {
        HeapTimingProbe.configure('dmlBelow', 9, 500000);
        HeapTimingProbe.dmlWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void dmlOverReported() {
        HeapTimingProbe.configure('dmlOverReported', 17, 1250000);
        HeapTimingProbe.dmlWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void dmlNearHard() {
        HeapTimingProbe.configure('dmlNearHard', 102, 600000);
        HeapTimingProbe.dmlWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void dmlOverHard() {
        HeapTimingProbe.configure('dmlOverHard', 102, 1500000);
        HeapTimingProbe.dmlWithHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodExitBelow() {
        HeapTimingProbe.configure('methodExitBelow', 9, 500000);
        List<String> result = HeapTimingProbe.returnHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerLive=' + Limits.getHeapSize());
        result.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerCleared=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodExitOverReported() {
        HeapTimingProbe.configure('methodExitOverReported', 17, 1250000);
        List<String> result = HeapTimingProbe.returnHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerLive=' + Limits.getHeapSize());
        result.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerCleared=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodExitNearHard() {
        HeapTimingProbe.configure('methodExitNearHard', 102, 600000);
        List<String> result = HeapTimingProbe.returnHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerLive=' + Limits.getHeapSize());
        result.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerCleared=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void methodExitOverHard() {
        HeapTimingProbe.configure('methodExitOverHard', 102, 1500000);
        List<String> result = HeapTimingProbe.returnHeap();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerLive=' + Limits.getHeapSize());
        result.clear();
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerCleared=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void clearBeforeReturnBelow() {
        HeapTimingProbe.configure('clearBeforeReturnBelow', 9, 500000);
        List<String> result = HeapTimingProbe.returnAfterClear();
        System.assertEquals(0, result.size());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void clearBeforeReturnOverReported() {
        HeapTimingProbe.configure('clearBeforeReturnOverReported', 17, 1250000);
        List<String> result = HeapTimingProbe.returnAfterClear();
        System.assertEquals(0, result.size());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void clearBeforeReturnOverHard() {
        HeapTimingProbe.configure('clearBeforeReturnOverHard', 102, 1500000);
        List<String> result = HeapTimingProbe.returnAfterClear();
        System.assertEquals(0, result.size());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void transactionExitBelow() {
        HeapTimingProbe.configure('transactionExitBelow', 9, 500000);
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        HeapTimingProbe.retained = values;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void transactionExitOverReported() {
        HeapTimingProbe.configure('transactionExitOverReported', 17, 1250000);
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        HeapTimingProbe.retained = values;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void transactionExitNearHard() {
        HeapTimingProbe.configure('transactionExitNearHard', 102, 600000);
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        HeapTimingProbe.retained = values;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void transactionExitOverHard() {
        HeapTimingProbe.configure('transactionExitOverHard', 102, 1500000);
        List<String> values = new List<String>();
        String chunk = 'x'.repeat(500000);
        for (Integer i = 0; i < HeapTimingProbe.items; i++) {
            values.add(chunk + i);
        }
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
        values.add('y'.repeat(HeapTimingProbe.growth));
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
        HeapTimingProbe.retained = values;
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void describeSmall() {
        HeapTimingProbe.configure('describeSmall', 10, 0);
        System.assertEquals(10, HeapTimingDescribe.first.size());
        System.assertEquals(10, HeapTimingDescribe.second.size());
        String key = new List<String>(HeapTimingDescribe.first.keySet())[0];
        System.assertEquals(HeapTimingDescribe.first.get(key).getName(), HeapTimingDescribe.second.get(key).getName());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|read=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void describeFull() {
        HeapTimingProbe.configure('describeFull', 2000, 0);
        System.assertEquals(2000, HeapTimingDescribe.first.size());
        System.assertEquals(2000, HeapTimingDescribe.second.size());
        String key = new List<String>(HeapTimingDescribe.first.keySet())[0];
        System.assertEquals(HeapTimingDescribe.first.get(key).getName(), HeapTimingDescribe.second.get(key).getName());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|read=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }

    @IsTest static void describeHardControl() {
        HeapTimingProbe.configure('describeHardControl', 2000, 120);
        System.assertEquals(2000, HeapTimingDescribe.first.size());
        System.assertEquals(2000, HeapTimingDescribe.second.size());
        String key = new List<String>(HeapTimingDescribe.first.keySet())[0];
        System.assertEquals(HeapTimingDescribe.first.get(key).getName(), HeapTimingDescribe.second.get(key).getName());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|read=' + Limits.getHeapSize());
        System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
    }
}
