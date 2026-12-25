public class WishEqualsObject {
    public Integer x;
    public WishEqualsObject(Integer x) { this.x = x; }
    public Boolean equals(Object other) { return other instanceof WishEqualsObject && ((WishEqualsObject) other).x == x; }
    public Integer hashCode() { return x; }
}
