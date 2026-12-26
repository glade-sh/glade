public virtual class Base61 {
    public static Integer rank = 1;
    public String asked() {
        String out = '';
        out += (rank++);
        return out;
    }
    public void more() {
        rank += 10;
        rank = rank + 1;
    }
}
