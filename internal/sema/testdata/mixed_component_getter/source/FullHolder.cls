public class FullHolder { public String marker; public static FullHolder Instance { get { if (Instance == null) { Instance = new FullHolder(); } return Instance; } } }
