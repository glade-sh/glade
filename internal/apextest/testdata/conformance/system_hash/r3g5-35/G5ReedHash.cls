public class G5ReedHash {
    public static Integer calls = 0;
    public Boolean equals(Object other) {
        return other instanceof G5ReedHash;
    }
    public Integer hashCode() {
        calls++;
        return 431;
    }
}
