Id a = Id.valueOf('001000000000001'); Id b = Id.valueOf('001000000000002');
String s15 = '001000000000001'; String s18 = String.valueOf(a); String t15 = '001000000000003';
List<String> r = new List<String>();
Map<Id,Integer> m = new Map<Id,Integer>{a => 1, b => 2};
Map<String,Integer> o = m;
try { m.put(a, 7); r.add('ok'); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.containsKey(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.keySet())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.values())); } catch (Exception e) { r.add(e.getTypeName()); }
try { o.put(a, 8); r.add('ok'); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.containsKey(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.keySet())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.values())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
System.assert(false, 'R|' + String.join(r, '|'));
