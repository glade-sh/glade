public class WishLexWrite {
    public static String name = 'outer';
    public virtual class Part {  public String told() { name = 'written'; return WishLexWrite.name; } }
    public class SubPart extends Part { public String name = 'sub'; public String own() { return name; } }
    
}
