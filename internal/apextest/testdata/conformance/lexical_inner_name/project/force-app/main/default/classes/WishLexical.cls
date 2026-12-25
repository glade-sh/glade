public class WishLexical {
    public static String name = 'outer';
    public virtual class Part {  public String told() { return name; } }
    public class SubPart extends Part { public String name = 'sub'; }
    
}
