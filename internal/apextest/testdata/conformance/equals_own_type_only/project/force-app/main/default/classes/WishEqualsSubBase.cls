public virtual class WishEqualsSubBase {
    public Integer x;
    public WishEqualsSubBase(Integer x) { this.x = x; }
    public Boolean equals(WishEqualsSubBase other) { return other.x == x; }
    public Integer hashCode() { return x; }
}
