Id a = Id.valueOf('001000000000001'); Id b = Id.valueOf('001000000000002');
String s15 = '001000000000001'; String s18 = String.valueOf(a); String t15 = '001000000000003';
List<String> r = new List<String>();
Object texts = new List<String>{s15, '001000000000002'};
List<Id> ids = (List<Id>)texts;
List<String> back = (List<String>)texts;
Set<Id> one = new Set<Id>{a, b};
try { r.add(String.valueOf(one.containsAll(ids))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(new Set<Id>(ids).contains(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { one.removeAll(ids); r.add('ok'); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(one.size())); } catch (Exception e) { r.add(e.getTypeName()); }
one = new Set<Id>{a, b};
try { one.retainAll(ids); r.add('ok'); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(one.size())); } catch (Exception e) { r.add(e.getTypeName()); }
one = new Set<Id>();
try { one.addAll(ids); r.add('ok'); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(one.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(one.contains(a))); } catch (Exception e) { r.add(e.getTypeName()); }
Map<Id,Integer> m = new Map<Id,Integer>{a => 1};
try { r.add(String.valueOf(m.get(ids[0]))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(m.containsKey(ids.get(0)))); } catch (Exception e) { r.add(e.getTypeName()); }
System.assert(false, 'R|' + String.join(r, '|'));
