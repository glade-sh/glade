public class RecordControl {
    public static Integer inspect() {
        Schema.Contact c = new Schema.Contact();
        c.LastName.addError('real');
        return c.getErrors().size();
    }
}
