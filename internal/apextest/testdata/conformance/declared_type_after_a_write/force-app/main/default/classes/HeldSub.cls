public class HeldSub extends HeldBase {
	public Integer own = 0;
	public void touch() { own = own + 1; }
	public void touchThis() { this.own = this.own + 1; }
}
