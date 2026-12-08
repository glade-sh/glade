interface G2Lantern { Integer shade(); }
class G2BrassLantern implements G2Lantern { public Integer shade() { return 7; } }
G2Lantern specimen = new G2BrassLantern();
System.assertEquals(7, specimen.shade());
