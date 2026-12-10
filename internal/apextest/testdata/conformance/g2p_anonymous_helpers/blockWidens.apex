Integer choose(Object x){return 11;}
class Caller { Integer choose(Integer x){return 22;} Integer observe(){return choose(2);} }
System.assert(false,'OBS|' + new Caller().observe());
