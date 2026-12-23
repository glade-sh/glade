public class HeapDerived extends HeapBase {
    public override void note(String s) { super.note(s); log.add(s + '!'); baseReq.setHeader('x' + log.size(), s); }
}
