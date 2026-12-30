public class LgFinal implements Finalizer { public void execute(FinalizerContext c) { System.debug('LG|finalizer cpu=' + Limits.getCpuTime()); } }
