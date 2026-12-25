public class JobRealQueue implements Queueable {
    public List<String> names;
    public List<String> again;
    public JobRealQueue(List<String> given) { names = given; again = given; }
    public void execute(QueueableContext c) { names.add('j'); JobReal.save('queueable', names, again); }
}
