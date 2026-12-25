public class WishLexMethod {
    public static String tell() { return 'outer'; }
    public virtual class Part {  public String told() { return tell(); } }
    public class SubPart extends Part { public String tell() { return 'sub'; } }
    
}
