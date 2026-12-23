public class UqvOk {
    private UqvX uqvX;
    public void field() {
        uqvX.setMethod(UqvX.Method.GET);
    }
    public void param(UqvX uqvX) {
        uqvX.setMethod(UqvX.Method.GET);
    }
    public void local() {
        UqvX uqvX = new UqvX();
        uqvX.setMethod(UqvX.Method.GET);
        uqvX.setMethod(uqvX.method.POST);
    }
}
