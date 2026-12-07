class G2Parent {}
class G2Child extends G2Parent {}
List<G2Child> specimen = new List<G2Child>();
if (specimen instanceof Iterable<G2Parent>) { System.debug('condition true'); }
