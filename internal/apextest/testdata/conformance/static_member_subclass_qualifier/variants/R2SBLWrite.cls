public class R2SBLWrite {
    public class Bus extends R2Outer {}
    public class Caller {
        public String go() { Bus.publish = 'written'; return 'done'; }
    }
}
