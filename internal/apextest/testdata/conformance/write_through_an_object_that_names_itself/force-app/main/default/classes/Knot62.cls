public virtual class Knot62 {
    public Knot62 link;
    public String name;
    public Integer count = 0;
    public List<Knot62> many = new List<Knot62>();
    public Knot62(String n) {
        name = n;
    }
    public void turn(Knot62 to) {
        link.link = to;
    }
    public void deep(Knot62 to) {
        this.link.link.link = to;
    }
}
