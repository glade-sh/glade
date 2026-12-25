public class WishLexPrivate {
    public static String name = 'outer';
    public virtual class Part {  public String told() { return name; } }
    public class SubPart extends Part { private String name = 'sub'; }
    
}
