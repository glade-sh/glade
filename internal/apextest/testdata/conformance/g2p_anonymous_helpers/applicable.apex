Integer pick(Integer value) { return 11; }
class Caller { Integer pick(Integer value) { return 22; } Integer read() { return pick(2); } }
System.assert(false, 'OBS|' + new Caller().read());
