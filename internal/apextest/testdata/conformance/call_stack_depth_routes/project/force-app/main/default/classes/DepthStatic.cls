public class DepthStatic {
    public static Integer down(Integer n) {
        if (n <= 1) {
            return 1;
        }
        return 1 + down(n - 1);
    }
}
