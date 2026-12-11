public class DepthOuter {
    public class Level {
        public Integer down(Integer n) {
            if (n <= 1) {
                return 1;
            }
            return 1 + down(n - 1);
        }
    }
}
