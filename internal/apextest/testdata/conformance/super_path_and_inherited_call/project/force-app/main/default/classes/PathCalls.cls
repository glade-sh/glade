public class PathCalls {
    public class Caller extends PathOwner {
        public String call() { return PathChoice.source(); }
    }
    public static String choices() {
        return new Caller().call() + ',' + PathChoice.source();
    }
}
