public class RopeGetter extends Rope {
    public Knot knot {
        get {
            throw new RopeException('getter ran');
        }
    }
    public class RopeException extends Exception {
    }
}
