public without sharing class RtLink62 implements Queueable {
 String tag; List<String> plan; String at; public RtLink62(String tag, List<String> plan, String at) { this.tag=tag; this.plan=plan; this.at=at; }
 public void execute(QueueableContext c) { if(at=='finalizer') System.attachFinalizer(new RtLast62(tag,plan)); else RtForm62.next(tag,plan); }
}
