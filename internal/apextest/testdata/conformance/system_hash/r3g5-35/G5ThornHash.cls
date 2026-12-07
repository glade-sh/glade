public class G5ThornHash {
    public static Integer calls = 0;
    public class ThornException extends Exception {}
    public Boolean equals(Object other) {
        return other instanceof G5ThornHash;
    }
    public Integer hashCode() {
        calls++;
        throw new ThornException('thorn hash');
    }
}
