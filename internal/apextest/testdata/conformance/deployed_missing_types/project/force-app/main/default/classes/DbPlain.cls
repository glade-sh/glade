public class DbPlain {
  public static void run() {
    Zork z = new Zork();
    z.go();
    String s = z.name;
    Zork.stat();
    Object o = z;
    insert z;
    List<Zork> zs = new List<Zork>();
    zs.add(z);
    Object p = new Zork(1);
    Object q = (Zork) o;
    nope(z);
  }
}
