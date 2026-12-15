Integer n = 3;
Integer bump() { n += 4; return n; }
class Caller { Integer read() { return bump(); } }
Integer observed = new Caller().read();
System.assert(false, 'OBS|' + observed + '/' + n);
