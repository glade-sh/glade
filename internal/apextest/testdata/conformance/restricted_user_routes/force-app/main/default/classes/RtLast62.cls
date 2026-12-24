public without sharing class RtLast62 implements Finalizer {
 String tag; List<String> plan; public RtLast62(String tag, List<String> plan) { this.tag=tag; this.plan=plan; }
 public void execute(FinalizerContext c) { RtForm62.next(tag,plan); }
}
