Id a = Id.valueOf('001000000000001'); Id b = Id.valueOf('001000000000002');
String s15 = '001000000000001'; String s18 = String.valueOf(a); String t15 = '001000000000003';
List<String> r = new List<String>();
Map<Id,Integer> m = new Map<Id,Integer>{a => 1, b => 2};
Map<String,Integer> o = m;
try { r.add(String.valueOf(new Set<Object>(o.keySet()).contains(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(new Set<Object>(o.keySet()).contains(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.keySet().contains(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.keySet().contains(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.keySet().contains(a))); } catch (Exception e) { r.add(e.getTypeName()); }
System.assert(false, 'R|' + String.join(r, '|'));
