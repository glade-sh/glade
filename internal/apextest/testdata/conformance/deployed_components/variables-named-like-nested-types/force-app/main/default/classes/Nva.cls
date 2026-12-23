public virtual class Nva {
  public static Nva.Inn inn = new Nva.Inn();
  public Nva.Obj obj;
  private static Nva.Prv prv;
  private Nva.Pri pri;
  public static Nva.Pty Pty { get { return Pty == null ? (Pty = new Nva.Pty()) : Pty; } private set; }
  public static Integer Num;
  public static Nva.Itf Itf;
  public class Inn { public Integer v; public Integer im() { return 1; } }
  public class Obj { public Integer v; public Integer im() { return 1; } }
  public class Prv { public Integer v; public Integer im() { return 1; } }
  public class Pri { public Integer v; public Integer im() { return 1; } }
  public class Pty { public Integer v; public Integer im() { return 1; } }
  public class Num { public Integer v; public Integer im() { return 1; } }
  public interface Itf { Integer im(); }
  public class Kid { public Nva.Dep Dep; }
  public class Dep { public Integer v; }
}
