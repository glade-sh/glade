public class WishLexStaticPrivate {
    private static String name = 'outer';
    public virtual class Part {  public String told() { return name; } }
    public class SubPart extends Part { public String name = 'sub'; }
    
}
