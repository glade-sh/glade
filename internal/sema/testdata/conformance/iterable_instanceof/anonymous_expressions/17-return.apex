class G2Parent {}
class G2Child extends G2Parent {}
Boolean g2Check(List<G2Child> specimen) {
    return specimen instanceof Iterable<G2Parent>;
}
System.assertEquals(true, g2Check(new List<G2Child>()));
