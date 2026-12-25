public class OneGetOnly {
    public static OneGetOnly one { get { if (one == null) { one = new OneGetOnly(); } return one; } }
}
