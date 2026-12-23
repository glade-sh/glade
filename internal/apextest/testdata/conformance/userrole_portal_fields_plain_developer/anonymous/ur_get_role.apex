String s;
try { Object v = new UserRole(Name = 'Probe').get('PortalRole'); s = 'value=' + v; }
catch (Exception e) { s = 'EXC|' + e.getTypeName() + '|' + e.getMessage(); }
System.debug('UR|get_role|' + s);
