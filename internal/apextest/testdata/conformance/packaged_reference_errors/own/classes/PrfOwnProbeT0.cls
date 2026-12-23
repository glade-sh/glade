@IsTest private class PrfOwnProbeT0 {
  @IsTest static void m_a01() { PrfOwnPub0.Pn v = new PrfOwnPub0.Pn(); System.assert(false, 'OBS|a01|' + String.valueOf(v.y())); }
  @IsTest static void m_a02() { pkgabsent1.PrfOwnPub0.Pn v = new pkgabsent1.PrfOwnPub0.Pn(); System.assert(false, 'OBS|a02|' + String.valueOf(v.y())); }
  @IsTest static void m_a03() { System.assert(false, 'OBS|a03|' + String.valueOf(PrfOwnPub0.x())); }
  @IsTest static void m_a04() { System.assert(false, 'OBS|a04|' + String.valueOf(pkgabsent1.PrfOwnPub0.x())); }
  @IsTest static void m_a05() { PrfOwnGlob0.Gn v = new PrfOwnGlob0.Gn(); System.assert(false, 'OBS|a05|' + String.valueOf(v.y())); }
  @IsTest static void m_a06() { pkgabsent1.PrfOwnGlob0.Gn v = new pkgabsent1.PrfOwnGlob0.Gn(); System.assert(false, 'OBS|a06|' + String.valueOf(v.y())); }
  @IsTest static void m_a07() { PrfOwnGlob0.Pn2 v = new PrfOwnGlob0.Pn2(); System.assert(false, 'OBS|a07|' + String.valueOf(v.y())); }
  @IsTest static void m_a08() { pkgabsent1.PrfOwnGlob0.Pn2 v = new pkgabsent1.PrfOwnGlob0.Pn2(); System.assert(false, 'OBS|a08|' + String.valueOf(v.y())); }
  @IsTest static void m_a09() { PrfOwnPub0 p = new PrfOwnPub0(); System.assert(false, 'OBS|a09|' + String.valueOf(p.inst())); }
  @IsTest static void m_a10() { pkgabsent1.PrfOwnPub0 p = new pkgabsent1.PrfOwnPub0(); System.assert(false, 'OBS|a10|' + String.valueOf(p.inst())); }
  @IsTest static void m_a11() { PrfOwnEnum0 e = PrfOwnEnum0.B; System.assert(false, 'OBS|a11|' + String.valueOf(e)); }
  @IsTest static void m_a12() { pkgabsent1.PrfOwnEnum0 e = pkgabsent1.PrfOwnEnum0.B; System.assert(false, 'OBS|a12|' + String.valueOf(e)); }
  @IsTest static void m_a15() { System.assert(false, 'OBS|a15|' + String.valueOf(Type.forName('PrfOwnPub0') == null ? 'null' : Type.forName('PrfOwnPub0').getName())); }
  @IsTest static void m_a16() { System.assert(false, 'OBS|a16|' + String.valueOf(Type.forName('pkgabsent1.PrfOwnPub0') == null ? 'null' : Type.forName('pkgabsent1.PrfOwnPub0').getName())); }
  @IsTest static void m_a17() { System.assert(false, 'OBS|a17|' + String.valueOf(Type.forName('pkgabsent1', 'PrfOwnPub0') == null ? 'null' : Type.forName('pkgabsent1', 'PrfOwnPub0').getName())); }
  @IsTest static void m_a18() { System.assert(false, 'OBS|a18|' + String.valueOf(Type.forName('PrfOwnPub0.Pn') == null ? 'null' : Type.forName('PrfOwnPub0.Pn').getName())); }
  @IsTest static void m_a19() { System.assert(false, 'OBS|a19|' + String.valueOf(Type.forName('pkgabsent1.PrfOwnPub0.Pn') == null ? 'null' : Type.forName('pkgabsent1.PrfOwnPub0.Pn').getName())); }
  @IsTest static void m_a20() { System.assert(false, 'OBS|a20|' + String.valueOf(Type.forName('PrfOwnPub0.Pv') == null ? 'null' : Type.forName('PrfOwnPub0.Pv').getName())); }
  @IsTest static void m_a21() { prfownpub0.pn v = new prfownpub0.pn(); System.assert(false, 'OBS|a21|' + String.valueOf(v.y())); }
  @IsTest static void m_a22() { PKGABSENT1.prfownpub0.PN v = new PKGABSENT1.prfownpub0.PN(); System.assert(false, 'OBS|a22|' + String.valueOf(v.y())); }
  @IsTest static void m_a23() { Type t = PrfOwnPub0.class; System.assert(false, 'OBS|a23|' + String.valueOf(t.getName())); }
  @IsTest static void m_a24() { Type t = pkgabsent1.PrfOwnPub0.Pn.class; System.assert(false, 'OBS|a24|' + String.valueOf(t.getName())); }
  @IsTest static void m_a25() { System.assert(false, 'OBS|a25|' + String.valueOf(String.valueOf(new PrfOwnPub0.Pn()).substringBefore(':'))); }
  @IsTest static void m_a26() { Object o = new PrfOwnPub0.Pn(); System.assert(false, 'OBS|a26|' + String.valueOf(o instanceof PrfOwnPub0.Pn)); }
  @IsTest static void m_a32() { Object o = new PrfOwnPub0(); System.assert(false, 'OBS|a32|' + String.valueOf(String.valueOf(o).substringBefore(':'))); }
  @IsTest static void m_a33() { System.assert(false, 'OBS|a33|' + String.valueOf(PrfOwnPub0.Pn.class.getName())); }
  @IsTest static void m_a34() { PrfOwnIface0 i; System.assert(false, 'OBS|a34|' + String.valueOf('ok')); }
  @IsTest static void m_a35() { System.assert(false, 'OBS|a35|' + String.valueOf(Type.forName('PrfOwnGlob0.Pn2') == null ? 'null' : Type.forName('PrfOwnGlob0.Pn2').getName())); }
}
