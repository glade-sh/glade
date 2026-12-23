public class FaCm2 {
  /* one
 two */ static void a() { Integer i = 'x'; }
  static void b() { Integer i = 'x'; } // t
  static void c() { /* a

 b */ /* q */ Integer i = 'x'; }
}
