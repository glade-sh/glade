Id a = Id.valueOf('001000000000001'); Id b = Id.valueOf('001000000000002');
String s15 = '001000000000001'; String s18 = String.valueOf(a); String t15 = '001000000000003';
List<String> r = new List<String>();
Object texts = new List<String>{s18, String.valueOf(b)};
List<Id> ids = (List<Id>)texts;
List<String> back = (List<String>)texts;
try { r.add(String.valueOf(ids.size())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(String.valueOf(ids[0]).length())); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.contains(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.indexOf(a))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.indexOf(b))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.contains(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.contains(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.indexOf(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.indexOf(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(back.contains(s15))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(back.contains(s18))); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids[0] == a)); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids.get(0) == a)); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(ids == new List<Id>{a, b})); } catch (Exception e) { r.add(e.getTypeName()); }
try { r.add(String.valueOf(String.valueOf(back[0]).length())); } catch (Exception e) { r.add(e.getTypeName()); }
System.assert(false, 'R|' + String.join(r, '|'));
