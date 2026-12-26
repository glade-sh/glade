public class JsChain implements Queueable {
    private String what;
    private String mode;
    public JsChain(String what, String mode) { this.what = what; this.mode = mode; }
    public void execute(QueueableContext c) { JsSub.go(what, mode); }
}
