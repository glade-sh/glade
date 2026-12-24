public without sharing class RtLast50 implements Finalizer {
 String tag; List<String> plan; public RtLast50(String tag, List<String> plan) { this.tag=tag; this.plan=plan; }
 public void execute(FinalizerContext c) { RtForm50.next(tag,plan); }
}
