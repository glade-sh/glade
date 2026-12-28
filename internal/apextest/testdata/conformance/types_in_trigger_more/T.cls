public class T {
    public class Box {
        public Integer n = 1;
    }
    public static Object make() { return new Box(); }
    public static String check(Object item) {
        Type f = Type.forName('T.Box');
        return new Box().n + ':' + Box.class.getName() + ':' + (item instanceof Box) + ':' +
            (f == null ? 'null' : f.getName() + ':' + (f == Box.class));
    }
}
