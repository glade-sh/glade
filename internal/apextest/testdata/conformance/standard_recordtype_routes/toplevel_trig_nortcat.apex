String s;
try {
  insert new Account(Name='BLAPROBE_nortcat'); s = BlaTrigOut.line;
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|trig_nortcat|' + s);
