public class G2pQ implements Queueable {
    public String id;
    public static String result = '';
    public G2pQ(String id) { this.id = id; }
    public void execute(QueueableContext qc) { result = G2pJ.run(id); }
    @future public static void fut(String id) { result = G2pJ.run(id); }
}
