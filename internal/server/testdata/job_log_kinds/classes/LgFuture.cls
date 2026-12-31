public class LgFuture { @future public static void run() { System.debug('LG|future cpu=' + Limits.getCpuTime()); Integer x = 1 / 0; } }
