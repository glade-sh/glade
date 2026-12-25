public class WishLexHeld {
    public static WishLexHeld held = new WishLexHeld(); public String text = 'outer';
    public virtual class Part {  public String told() { return held.text; } }
    public class SubPart extends Part { public Held held = new Held(); }
    public class Held { public String text = 'sub'; }
}
