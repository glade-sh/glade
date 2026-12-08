class G2Parent {}
class G2Child extends G2Parent {}
List<G2Child> specimen = new List<G2Child>();
Boolean verdict;
verdict = specimen instanceof Iterable<G2Parent>;
System.assertEquals(true, verdict);
