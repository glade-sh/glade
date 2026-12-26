public class ElmLexicalCaller {
    public class Caller {
        String pick(Set<Object> values) { return 'lexical'; }
        public String read() { return pick(new Set<Caller>()); }
    }
}
