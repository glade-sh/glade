public without sharing class RtLink68 implements Queueable {
 String tag; List<String> plan; String at; public RtLink68(String tag, List<String> plan, String at) { this.tag=tag; this.plan=plan; this.at=at; }
 public void execute(QueueableContext c) { if(at=='finalizer') System.attachFinalizer(new RtLast68(tag,plan)); else RtForm68.next(tag,plan); }
}
