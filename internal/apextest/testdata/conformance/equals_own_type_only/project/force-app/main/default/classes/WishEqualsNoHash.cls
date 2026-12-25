public class WishEqualsNoHash {
    public Integer x;
    public WishEqualsNoHash(Integer x) { this.x = x; }
    public Boolean equals(WishEqualsNoHash other) { return other.x == x; }
}
