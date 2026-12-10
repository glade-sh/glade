public class DepthCtor {
    public DepthCtor next;
    public Integer size = 1;
    public DepthCtor(Integer n) {
        if (n > 1) {
            next = new DepthCtor(n - 1);
            size = next.size + 1;
        }
    }
}
