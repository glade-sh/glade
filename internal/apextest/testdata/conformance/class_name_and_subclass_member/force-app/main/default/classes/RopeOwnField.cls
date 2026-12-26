public class RopeOwnField {
    public Knot knot;
    public Integer tie() {
        return Knot.twice(2);
    }
    public Integer tieStaticField() {
        return Knot.limitOf;
    }
}
