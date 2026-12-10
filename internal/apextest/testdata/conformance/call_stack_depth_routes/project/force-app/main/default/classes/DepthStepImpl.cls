public class DepthStepImpl implements DepthStep {
    public Integer step(Integer n) {
        if (n <= 1) {
            return 1;
        }
        DepthStep self = this;
        return 1 + self.step(n - 1);
    }
}
