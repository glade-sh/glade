public class VSub extends VBase implements Comparable {
	private String secret = 'sub secret';
	public override String me() { return 'sub me'; }
	public override String f(Object o) { return 'sub f object'; }
	public String f(String o) { return 'sub f string'; }
	public String openSub(VSub other) { return other.secret; }
	public Integer compareTo(Object other) { return 0; }
}
