Id a = Id.valueOf('001000000000001'); Id b = Id.valueOf('001000000000002');
String s15 = '001000000000001'; String s18 = String.valueOf(a); String t15 = '001000000000003';
List<String> r = new List<String>();
Map<Id,Integer> m = new Map<Id,Integer>{a => 1, b => 2};
Map<Object,Object> o = m;
try { r.add(String.valueOf(m.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.containsKey(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.get(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.get(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.containsKey(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.containsKey(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.get(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.get(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.keySet())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.keySet())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m == o)); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.equals(m))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.clone().get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.get(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(o.containsKey(a))); } catch (Exception e) { r.add(e.getTypeName()); }
System.assert(false, 'R|' + String.join(r, '|'));
