global class G5GlobalHash {
    public static Integer calls = 0;
    global Boolean equals(Object other) {
        return other instanceof G5GlobalHash;
    }
    global Integer hashCode() {
        calls++;
        return 613;
    }
}
