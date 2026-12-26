public class HidSub extends Hid {
    public void inherited() {
        try {
            fail('a');
        } catch (Exception e) {
            String own = 'local';
            trail += own + ' ' + this.own + ' ';
        } finally {
            trail += own + ' ';
            own = 'cleaned';
        }
        trail += own;
    }
    public void inheritedStatic() {
        try {
            fail('a');
        } catch (Exception e) {
            String tag = 'local';
            trail += tag + ' ';
        } finally {
            trail += tag + ' ';
        }
        trail += tag;
    }
}
