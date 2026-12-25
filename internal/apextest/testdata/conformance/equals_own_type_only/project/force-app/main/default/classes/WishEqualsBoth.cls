public class WishEqualsBoth {
    public Integer x;
    public WishEqualsBoth(Integer x) { this.x = x; }
    public Boolean equals(WishEqualsBoth other) { return true; }
    public Boolean equals(Object other) { return false; }
    public Integer hashCode() { return x; }
}
