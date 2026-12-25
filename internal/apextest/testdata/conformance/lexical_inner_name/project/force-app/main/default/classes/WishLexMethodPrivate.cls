public class WishLexMethodPrivate {
    private static String tell() { return 'outer'; }
    public virtual class Part {  public String told() { return tell(); } }
    public class SubPart extends Part { private String tell() { return 'sub'; } }
    
}
