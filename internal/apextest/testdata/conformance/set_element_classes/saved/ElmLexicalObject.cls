public class ElmLexicalObject {
    public class Caller {
        String pick(Set<Object> values) { return 'lexical'; }
        public String read() { return pick(new Set<Object>()); }
    }
}
