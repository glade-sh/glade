public class U0083QueueMarker implements Queueable {
    private String token;
    public U0083QueueMarker(String token) { this.token = token; }
    public void execute(QueueableContext ctx) {
        insert new Account(Name = 'U0083 queue ' + token);
    }
}
