public class RopeOwnFull {
    public Knot knot = new Knot();
    public Integer tie() {
        return Knot.twice(2);
    }
    public Integer tieStaticField() {
        return Knot.limitOf;
    }
}
