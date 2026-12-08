public class G2Family {
    public virtual class Root {}
    public virtual class Branch extends Root {}
    public class Leaf extends Branch {}
    public interface Contract {}
    public class Member implements Contract {}
}
