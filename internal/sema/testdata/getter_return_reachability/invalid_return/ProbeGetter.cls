public class ProbeGetter {
    public Boolean ready {
        get {
            try {
                if (UserInfo.getUserId() != null) {
                    return true;
                } else {
                    return false;
                }
                return Date.today();
            } catch (Exception e) {
                return false;
            }
        }
    }
}
