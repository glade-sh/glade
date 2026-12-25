String r;
r = new OvSub().viaThis() + ',' + new OvSub().plain() + ',' + new OvSub().told('x'); OvBase b = new OvSub(); r += ',' + b.told('x');
System.debug('got ' + r);
