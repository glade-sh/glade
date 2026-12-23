public class Upb04 {
    static Integer cache;
    static Integer state;
    static Integer count;
    static Integer total;
    public class Sub extends UpbOuter {
        public void run() {
            cache = 1;
            Integer i = state;
            i = cache;
            count = 1;
            i = total;
        }
    }
}
