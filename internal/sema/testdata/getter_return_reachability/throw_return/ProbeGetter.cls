public class ProbeGetter {
    public Boolean ready {
        get {
            try {
                throw new IllegalArgumentException();
                return true;
            } catch (Exception e) {
                return false;
            }
        }
    }
}
