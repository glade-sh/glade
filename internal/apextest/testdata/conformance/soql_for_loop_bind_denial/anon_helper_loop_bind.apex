String s;
try { s = 'OK|' + TvLoop.loopBind('k%'); } catch (Exception e) { s = e.getTypeName() + '|' + e.getMessage(); }
System.debug('OBS ' + s);
