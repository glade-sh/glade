public class IterStrings implements Iterable<String> {
    public Iterator<String> iterator() {
        return new IterOnly();
    }
}
