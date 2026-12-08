public class G5NullHash {
    public static Integer calls = 0;
    public Boolean equals(Object other) {
        return other instanceof G5NullHash;
    }
    public Integer hashCode() {
        calls++;
        return null;
    }
}
