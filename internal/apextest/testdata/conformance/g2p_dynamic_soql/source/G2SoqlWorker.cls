public class G2SoqlWorkerVERSION implements Queueable {
    private String queryText;
    public G2SoqlWorkerVERSION(String q) { queryText = q; }
    public static void probe(String q) { List<SObject> rows = Database.query(q); }
    public void execute(QueueableContext ctx) { List<SObject> rows = Database.query(queryText); }
}
