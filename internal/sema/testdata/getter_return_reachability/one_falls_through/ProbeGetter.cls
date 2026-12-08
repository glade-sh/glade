public class ProbeGetter {
    public Boolean ready {
        get {
            try {
                if (UserInfo.getUserId() != null) {
                    return true;
                } else {
                    // Continue to the final return.
                }
                return true;
            } catch (Exception e) {
                return false;
            }
        }
    }
}
