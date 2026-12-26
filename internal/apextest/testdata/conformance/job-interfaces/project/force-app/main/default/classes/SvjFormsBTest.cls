@IsTest private class SvjFormsBTest {
  @IsTest static void dPluginSched() { Test.startTest(); SvjLog.sched(new SvjDPlugin()); SvjLog.finish(); }
  @IsTest static void qCacheQueue() { Test.startTest(); SvjLog.queue(new SvjQCache()); SvjLog.finish(); }
  @IsTest static void bCacheBatch() { Test.startTest(); SvjLog.batch(new SvjBCache()); SvjLog.finish(); }
  @IsTest static void dCacheSched() { Test.startTest(); SvjLog.sched(new SvjDCache()); SvjLog.finish(); }
  @IsTest static void qOwnQueue() { Test.startTest(); SvjLog.queue(new SvjQOwn()); SvjLog.finish(); }
  @IsTest static void bOwnBatch() { Test.startTest(); SvjLog.batch(new SvjBOwn()); SvjLog.finish(); }
  @IsTest static void dOwnSched() { Test.startTest(); SvjLog.sched(new SvjDOwn()); SvjLog.finish(); }
  @IsTest static void subQthenBQueue() { Test.startTest(); SvjLog.queue(new SvjSubQthenB()); SvjLog.finish(); }
  @IsTest static void subQthenBBatch() { Test.startTest(); SvjLog.batch(new SvjSubQthenB()); SvjLog.finish(); }
  @IsTest static void subBthenQQueue() { Test.startTest(); SvjLog.queue(new SvjSubBthenQ()); SvjLog.finish(); }
  @IsTest static void subBthenQBatch() { Test.startTest(); SvjLog.batch(new SvjSubBthenQ()); SvjLog.finish(); }
  @IsTest static void subPlainQueue() { Test.startTest(); SvjLog.queue(new SvjSubPlain()); SvjLog.finish(); }
  @IsTest static void subPlainBatch() { Test.startTest(); SvjLog.batch(new SvjSubPlain()); SvjLog.finish(); }
  @IsTest static void subQthenDQueue() { Test.startTest(); SvjLog.queue(new SvjSubQthenD()); SvjLog.finish(); }
  @IsTest static void subQthenDBatch() { Test.startTest(); SvjLog.batch(new SvjSubQthenD()); SvjLog.finish(); }
  @IsTest static void subComparableQueue() { Test.startTest(); SvjLog.queue(new SvjSubComparable()); SvjLog.finish(); }
  @IsTest static void subComparableBatch() { Test.startTest(); SvjLog.batch(new SvjSubComparable()); SvjLog.finish(); }
  @IsTest static void viaOwnQueue() { Test.startTest(); SvjLog.queue(new SvjViaOwn()); SvjLog.finish(); }
  @IsTest static void viaOwnQQueue() { Test.startTest(); SvjLog.queue(new SvjViaOwnQ()); SvjLog.finish(); }
  @IsTest static void viaOwnQBatch() { Test.startTest(); SvjLog.batch(new SvjViaOwnQ()); SvjLog.finish(); }
  @IsTest static void viaOwnQBQueue() { Test.startTest(); SvjLog.queue(new SvjViaOwnQB()); SvjLog.finish(); }
  @IsTest static void viaOwnQBBatch() { Test.startTest(); SvjLog.batch(new SvjViaOwnQB()); SvjLog.finish(); }
  @IsTest static void viaOwnBQueue() { Test.startTest(); SvjLog.queue(new SvjViaOwnB()); SvjLog.finish(); }
  @IsTest static void subAbsQueue() { Test.startTest(); SvjLog.queue(new SvjSubAbs()); SvjLog.finish(); }
  @IsTest static void subAbsBatch() { Test.startTest(); SvjLog.batch(new SvjSubAbs()); SvjLog.finish(); }
  @IsTest static void oneQueue() { Test.startTest(); SvjLog.queue(new SvjHold.One()); SvjLog.finish(); }
  @IsTest static void oneBatch() { Test.startTest(); SvjLog.batch(new SvjHold.One()); SvjLog.finish(); }
  @IsTest static void oneSched() { Test.startTest(); SvjLog.sched(new SvjHold.One()); SvjLog.finish(); }
  @IsTest static void oneLater() { Test.startTest(); SvjLog.later(new SvjHold.One()); SvjLog.finish(); }
  @IsTest static void inBothQueue() { Test.startTest(); SvjLog.queue(new SvjHold.InBoth()); SvjLog.finish(); }
  @IsTest static void inBothBatch() { Test.startTest(); SvjLog.batch(new SvjHold.InBoth()); SvjLog.finish(); }
  @IsTest static void inBothSched() { Test.startTest(); SvjLog.sched(new SvjHold.InBoth()); SvjLog.finish(); }
  @IsTest static void inBothLater() { Test.startTest(); SvjLog.later(new SvjHold.InBoth()); SvjLog.finish(); }
  @IsTest static void inSchedQueue() { Test.startTest(); SvjLog.queue(new SvjHold.InSched()); SvjLog.finish(); }
  @IsTest static void inSchedBatch() { Test.startTest(); SvjLog.batch(new SvjHold.InSched()); SvjLog.finish(); }
  @IsTest static void inSchedSched() { Test.startTest(); SvjLog.sched(new SvjHold.InSched()); SvjLog.finish(); }
  @IsTest static void inSchedLater() { Test.startTest(); SvjLog.later(new SvjHold.InSched()); SvjLog.finish(); }
  @IsTest static void inCompareQueue() { Test.startTest(); SvjLog.queue(new SvjHold.InCompare()); SvjLog.finish(); }
  @IsTest static void inCompareBatch() { Test.startTest(); SvjLog.batch(new SvjHold.InCompare()); SvjLog.finish(); }
  @IsTest static void inCompareSched() { Test.startTest(); SvjLog.sched(new SvjHold.InCompare()); SvjLog.finish(); }
  @IsTest static void inCompareLater() { Test.startTest(); SvjLog.later(new SvjHold.InCompare()); SvjLog.finish(); }
  @IsTest static void nothingQueue() { Test.startTest(); SvjLog.queue(null); SvjLog.finish(); }
  @IsTest static void nothingBatch() { Test.startTest(); SvjLog.batch(null); SvjLog.finish(); }
  @IsTest static void nothingSched() { Test.startTest(); SvjLog.sched(null); SvjLog.finish(); }
  @IsTest static void nothingLater() { Test.startTest(); SvjLog.later(null); SvjLog.finish(); }
  @IsTest static void nothingFin() { Test.startTest(); SvjLog.fin(null); SvjLog.finish(); }
  @IsTest static void textQueue() { Test.startTest(); SvjLog.queue('x'); SvjLog.finish(); }
  @IsTest static void textBatch() { Test.startTest(); SvjLog.batch('x'); SvjLog.finish(); }
  @IsTest static void textSched() { Test.startTest(); SvjLog.sched('x'); SvjLog.finish(); }
  @IsTest static void textLater() { Test.startTest(); SvjLog.later('x'); SvjLog.finish(); }
  @IsTest static void textFin() { Test.startTest(); SvjLog.fin('x'); SvjLog.finish(); }
  @IsTest static void plainClassQueue() { Test.startTest(); SvjLog.queue(new SvjPlain()); SvjLog.finish(); }
  @IsTest static void plainClassBatch() { Test.startTest(); SvjLog.batch(new SvjPlain()); SvjLog.finish(); }
  @IsTest static void plainClassSched() { Test.startTest(); SvjLog.sched(new SvjPlain()); SvjLog.finish(); }
  @IsTest static void plainClassLater() { Test.startTest(); SvjLog.later(new SvjPlain()); SvjLog.finish(); }
  @IsTest static void plainClassFin() { Test.startTest(); SvjLog.fin(new SvjPlain()); SvjLog.finish(); }
  @IsTest static void jobQBQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQB(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobQBBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQB(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobQBSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQB(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobQBFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQB(), 'fin')); SvjLog.finish(); }
  @IsTest static void jobQDQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQD(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobQDBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQD(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobQDSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQD(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobQDFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQD(), 'fin')); SvjLog.finish(); }
  @IsTest static void jobQFinalizerQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQFinalizer(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobQFinalizerBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQFinalizer(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobQFinalizerSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQFinalizer(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobQFinalizerFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQFinalizer(), 'fin')); SvjLog.finish(); }
  @IsTest static void jobBQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjB(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobBBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjB(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobBSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjB(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobBFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjB(), 'fin')); SvjLog.finish(); }
  @IsTest static void jobDQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjD(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobDBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjD(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobDSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjD(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobDFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjD(), 'fin')); SvjLog.finish(); }
  @IsTest static void jobQComparableQueue() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQComparable(), 'queue')); SvjLog.finish(); }
  @IsTest static void jobQComparableBatch() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQComparable(), 'batch')); SvjLog.finish(); }
  @IsTest static void jobQComparableSched() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQComparable(), 'sched')); SvjLog.finish(); }
  @IsTest static void jobQComparableFin() { Test.startTest(); System.enqueueJob(new SvjCaller(new SvjQComparable(), 'fin')); SvjLog.finish(); }
  @IsTest static void typeQB() { Test.startTest(); SvjLog.queue(Type.forName('SvjQB').newInstance()); SvjLog.finish(); }
  @IsTest static void optionsQB() { Test.startTest(); try { AsyncOptions o = new AsyncOptions(); o.MaximumQueueableStackDepth = 3; System.enqueueJob(new SvjQB(), o); } catch (Exception e) { SvjLog.seen.add(e.getTypeName() + ': ' + e.getMessage()); } SvjLog.finish(); }
  @IsTest static void delayQB() { Test.startTest(); try { System.enqueueJob(new SvjQB(), 3); } catch (Exception e) { SvjLog.seen.add(e.getTypeName() + ': ' + e.getMessage()); } SvjLog.finish(); }
  @IsTest static void fiftyOne() { Test.startTest(); for (Integer i = 0; i < 50; i++) { System.enqueueJob(new SvjQ()); } try { System.enqueueJob(new SvjQB()); } catch (Exception e) { SvjLog.seen.add(e.getTypeName() + ': ' + e.getMessage()); } System.assert(false, String.join(SvjLog.seen, ' / ')); }
  @IsTest static void noStart() { SvjLog.queue(new SvjQB()); System.assert(false, String.join(SvjLog.seen, ' / ')); }
}
