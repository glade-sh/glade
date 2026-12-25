public class WishEquals {
    public Integer x;
    public WishEquals(Integer x) { this.x = x; }
    public Boolean equals(WishEquals other) { return other.x == x; }
    public Integer hashCode() { return x; }
}
