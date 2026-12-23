public class Upb02 extends UpbHost {
    public Integer run() {
        return this.active() + super.active() + active();
    }
    public override Integer active() { return super.active(); }
}
