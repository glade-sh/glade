public class R2SBCRead {
    public class Bus extends R2Outer {}
    public class Caller extends R2StoreB {
        public String go() { return Bus.publish; }
    }
}
