public class SimpleHolder { private static SimpleHolder backing = new SimpleHolder(); public static SimpleHolder Instance { get { return backing; } } }
