public class VfFailController {
    public VfFailController() {
        throw new VfFailException('page boom');
    }
    public String getText() {
        return 'never';
    }
}
