public class RopeOwnProperty {
    public Knot knot { get; set; }
    public Integer tie() {
        return Knot.twice(2);
    }
    public Integer tieStaticField() {
        return Knot.limitOf;
    }
}
