String o = '';
for (String s : new List<String>{'custom-column','standard-column','entity','filtered-groups'}) {
 try { o += s + '=' + MeadowProbe.observe(s) + '#'; } catch (Exception e) { o += s + '=EXC:' + e.getTypeName() + ':' + e.getMessage() + '#'; }
}
for (String s : new List<String>{'bare-column','bare-standard-column','bare-entity','bare-groups'}) {
 try { o += s + '=' + MeadowBareProbe.observe(s) + '#'; } catch (Exception e) { o += s + '=EXC:' + e.getTypeName() + ':' + e.getMessage() + '#'; }
}
try { o += 'static-init=' + MeadowBareProbe.observe('static-init'); } catch (Exception e) { o += 'static-init=EXC:' + e.getTypeName() + ':' + e.getMessage(); }
System.assert(false, 'OBS|' + o);
