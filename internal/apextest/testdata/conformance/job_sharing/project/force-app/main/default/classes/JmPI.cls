public inherited sharing class JmPI implements Queueable {
    private String z;
    public JmPI(String z) { this.z = z; }
    public void execute(QueueableContext c) { if (z == 'W') System.attachFinalizer(new JmZW()); if (z == 'O') System.attachFinalizer(new JmZO()); if (z == 'I') System.attachFinalizer(new JmZI()); if (z == 'N') System.attachFinalizer(new JmZN()); }
}
