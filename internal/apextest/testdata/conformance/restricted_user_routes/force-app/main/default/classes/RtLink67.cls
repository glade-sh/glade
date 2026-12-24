public without sharing class RtLink67 implements Queueable {
 String tag; List<String> plan; String at; public RtLink67(String tag, List<String> plan, String at) { this.tag=tag; this.plan=plan; this.at=at; }
 public void execute(QueueableContext c) { if(at=='finalizer') System.attachFinalizer(new RtLast67(tag,plan)); else RtForm67.next(tag,plan); }
}
