public class HeapWritesHolder {
    public enum Kind { ONE, TWO }

    // Records the DML engine built for the trigger outlive it here.
    public static List<Lead> kept = new List<Lead>();
    public static Map<Id, Lead> keptById = new Map<Id, Lead>();

    public static HeapWritesHolder instance {
        get {
            if (instance == null) {
                instance = new HeapWritesHolder();
            }
            return instance;
        }
        private set;
    }

    public List<String> last = new List<String>();
    public Map<Id, List<SObject>> rows = new Map<Id, List<SObject>>();

    public void note(String text) {
        last.add(text);
    }

    public Map<Id, List<SObject>> same(Map<Id, List<SObject>> given) {
        return given;
    }
}
