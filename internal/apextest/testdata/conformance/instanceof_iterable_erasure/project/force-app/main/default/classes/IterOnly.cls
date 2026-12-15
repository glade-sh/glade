public class IterOnly implements Iterator<String> {
    private Integer left = 1;
    public Boolean hasNext() {
        return left > 0;
    }
    public String next() {
        left--;
        return 'only';
    }
}
