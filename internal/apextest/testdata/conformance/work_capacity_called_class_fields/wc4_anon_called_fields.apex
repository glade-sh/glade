String got;
try { got = Wc4CalledFields.run(); } catch (Exception e) { got = 'EXC ' + e.getTypeName() + ': ' + e.getMessage(); }
System.debug('OBS called=' + got);
