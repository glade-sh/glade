Integer pick(Integer value) { return value + 7; }
class Caller { Integer read() { return pick(2); } }
System.assert(false, 'OBS|' + new Caller().read());
