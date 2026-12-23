public class HeapCodedException extends Exception {
    public Integer code;
    // An overload: a String still goes to the setter every exception has.
    public void setMessage(Integer code) {
        this.code = code;
    }
    public void setMessage(List<Integer> codes) {
        super.setMessage(HeapHolder.big(codes[0]));
        this.code = codes[0];
    }
    public void initCause(Integer code) {
        this.code = code;
    }
    public void tellThroughSuper(String text) {
        super.setMessage(text);
        this.code = 1;
    }
    public void tell(String text) {
        setMessage(text);
        this.code = 2;
    }
    public void blame(Exception cause) {
        initCause(cause);
        this.code = 3;
    }
}
