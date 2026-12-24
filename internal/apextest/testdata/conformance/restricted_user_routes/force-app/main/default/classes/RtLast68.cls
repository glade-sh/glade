public without sharing class RtLast68 implements Finalizer {
 String tag; List<String> plan; public RtLast68(String tag, List<String> plan) { this.tag=tag; this.plan=plan; }
 public void execute(FinalizerContext c) { RtForm68.next(tag,plan); }
}
