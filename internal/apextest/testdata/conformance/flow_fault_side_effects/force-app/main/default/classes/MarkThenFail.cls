public without sharing class MarkThenFail {
    public class Input { @InvocableVariable public String word; }
    @InvocableMethod public static void run(List<Input> inputs) {
        List<Contact> marks = new List<Contact>();
        for (Input item : inputs) marks.add(new Contact(LastName = 'mark', Department = item.word));
        insert marks;
        SideLog.events += ' A' + inputs.size();
        for (Input item : inputs) if (item.word.contains('boom')) throw new SideLog.BoomException('thrown action');
    }
}
