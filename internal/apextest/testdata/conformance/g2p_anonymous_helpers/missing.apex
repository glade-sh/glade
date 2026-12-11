Integer pick(Date value) { return 11; }
class Caller { Integer read() { return pick(2); } }
System.assert(false, 'OBS|' + new Caller().read());
