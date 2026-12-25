public class WishLexOwn {
    public static String name = 'outer';
    public virtual class Part { public String name = 'part'; public String told() { return name; } }
    public class SubPart extends Part {  }
    
}
