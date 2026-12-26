public virtual class VBase implements VFace {
	public List<String> rows = new List<String>();
	public String text = 'x';
	public Integer count = 0;
	public String auto { get; set; }
	public void markThis() { this.text = 'm'; }
	public void markPlain() { text = 'm'; }
	public VBase friend;
	public VHold owner;
	private String secret = 'base secret';
	public virtual String me() { return 'base me'; }
	public virtual String f(Object o) { return 'base f'; }
	public String open(VBase other) { return other.secret; }
	public void grow() { rows.add('g'); }
}
