Integer collision(Integer value) { return 11; }
class Caller { Integer read() { return collision(2); } }
System.assert(false, 'OBS|' + new Caller().read());
