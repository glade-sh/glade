public without sharing class RtLink50 implements Queueable {
 String tag; List<String> plan; String at; public RtLink50(String tag, List<String> plan, String at) { this.tag=tag; this.plan=plan; this.at=at; }
 public void execute(QueueableContext c) { if(at=='finalizer') System.attachFinalizer(new RtLast50(tag,plan)); else RtForm50.next(tag,plan); }
}
