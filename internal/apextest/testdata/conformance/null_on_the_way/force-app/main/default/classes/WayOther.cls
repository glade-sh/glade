public class WayOther extends Way {
    public WayOther(String label) {
        super(label);
    }
    public override String told(Object ignored) {
        return 'other ' + label;
    }
}
