public class HistGetter { public static Integer initializations = 0; public static String value { get { if (value == null) { initializations++; value = 'ready'; } return value; } } }
