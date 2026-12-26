public class VMade {
	public String how;
	public VMade(VSub p) { how = 's'; }
	public VMade(VBase p) { how = 'b'; }
	public VMade(Object p) { how = 'o'; }
	public VMade(VSub p, Integer n) { this(p); how += '1'; }
	public VMade(Object p, Integer n) { this(p); how += '2'; }
}
