public class DbPlainSig {
  Zork f;
  static Zork make(Zork z) { z.go(); return z; }
  public void run() { f.go(); this.f.go(); String s = f.name; make(null).go(); }
}
