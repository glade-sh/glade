public class R2SBLCall {
    public class Bus extends R2Outer {}
    public class Caller {
        public String go() { return Bus.m(); }
    }
}
