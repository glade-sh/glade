public class WishLexPropertyOuter {
    public static String name { get { return 'outer'; } }
    public virtual class Part {  public String told() { return name; } }
    public class SubPart extends Part { public String name = 'sub'; }
    
}
