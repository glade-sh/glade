public class ProbeGetter {
    public Boolean ready {
        get {
            try {
                if (UserInfo.getUserId() != null) {
                    return true;
                } else {
                    return false;
                }
                return true;
            } catch (Exception e) {
                return false;
            }
        }
    }
}
