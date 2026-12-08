public class HeapSeedWorker implements Queueable {
        public void execute(QueueableContext context) { sample(); }
        @future public static void runFuture() { sample(); }
        public static void sampleArgs(String kind, Integer target) { Integer h=Limits.getHeapSize(); System.assert(false,'seed='+h); }
        public static void sample() { Integer h = Limits.getHeapSize(); System.assert(false, 'seed='+h); }
    }