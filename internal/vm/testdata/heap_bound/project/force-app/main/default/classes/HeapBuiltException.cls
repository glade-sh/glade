// The platform fills in the line and the stack trace after this constructor
// body has run.
public class HeapBuiltException extends Exception {
    public List<String> notes = new List<String>{ 'first' };
    public HeapBuiltException(Integer i) {
        this('built ' + i);
        notes.add('second ' + i);
    }
}
