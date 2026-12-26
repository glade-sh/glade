public class TurnOther extends Turn {
    public TurnOther(String label) {
        super(label);
    }
    public override String told(Object ignored) {
        return 'other ' + label;
    }
}
