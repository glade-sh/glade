public without sharing class RtLast67 implements Finalizer {
 String tag; List<String> plan; public RtLast67(String tag, List<String> plan) { this.tag=tag; this.plan=plan; }
 public void execute(FinalizerContext c) { RtForm67.next(tag,plan); }
}
