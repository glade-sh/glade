public class G2ReceiverOwner {
    public enum Hue { Amber }
    public Map<Hue, Integer> palette = new Map<Hue, Integer>();
    public Map<Hue, Integer> colors { get { return palette; } }
    public static Map<Hue, Integer> createMap() {
        return new Map<Hue, Integer>();
    }
}
