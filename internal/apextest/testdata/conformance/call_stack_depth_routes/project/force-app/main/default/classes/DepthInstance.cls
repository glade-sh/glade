public class DepthInstance {
    public Integer down(Integer n) {
        if (n <= 1) {
            return 1;
        }
        return 1 + this.down(n - 1);
    }
}
