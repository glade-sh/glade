public class MockDispatchShapes {
    public virtual class A {
        public String accept(Visitor v) { return v.visit(this); }
    }

    public class ChildOfA extends A {}

    public class B {
        public String accept(Visitor v) { return v.visit(this); }
    }

    public interface Visitor {
        String visit(A value);
        String visit(B value);
        String visit(Object value);
    }

    public class RecordingVisitor implements Visitor {
        public String visit(A value) { return 'A'; }
        public String visit(ChildOfA value) { return 'ChildOfA'; }
        public String visit(B value) { return 'B'; }
        public String visit(Object value) { return 'Object'; }
    }

    public interface Verifier {
        Boolean isOrdered();
    }

    public virtual class BaseVerifier implements Verifier {
        public Boolean isOrdered() { return true; }
        public virtual String register(Mocks mocks) { return 'base'; }
    }

    public class OrderedVerifier extends BaseVerifier {}

    public class Mocks {
        public String setOrderedVerifier(Object value) { return 'Object'; }
        public String setOrderedVerifier(List<Verifier> value) { return 'List'; }
        public String setOrderedVerifier(Map<String, Verifier> value) { return 'Map'; }
        public String setOrderedVerifier(Verifier value) { return 'Verifier'; }
        public String setOrderedVerifier(OrderedVerifier value) { return 'OrderedVerifier'; }

        public String setOrderedVerifier(Boolean clear, Verifier value) {
            return value == null && clear ? 'clear' : 'keep';
        }

        public String setOrderedVerifier(Object clear, B value) { return 'other clear'; }

        public String clearVerifier(Id key, Map<Id, List<String>> value) { return 'Id'; }
        public String clearVerifier(String key, B value) { return 'String'; }

        public String registerInOrder(InOrder value) { return 'in order'; }

        public String onlyVerifier(B value) { return 'B'; }

        public String onlyVerifier(Verifier value) {
            return value.isOrdered() ? 'ordered' : 'unordered';
        }
    }

    public class InOrder extends BaseVerifier {
        public Verifier fieldValue = new OrderedVerifier();

        public Verifier methodValue() {
            return fieldValue;
        }

        public override String register(Mocks mocks) {
            return mocks.registerInOrder(this);
        }

        public void install(Mocks mocks, Boolean useField) {
            System.assertEquals('Verifier', mocks.setOrderedVerifier(this), 'in-order verifier');
            System.assertEquals('Verifier', mocks.setOrderedVerifier(fieldValue), 'field');
            System.assertEquals('Verifier', mocks.setOrderedVerifier(methodValue()), 'return');
            System.assertEquals('Verifier', mocks.setOrderedVerifier(useField ? fieldValue : methodValue()), 'ternary');
            System.assertEquals('OrderedVerifier', mocks.setOrderedVerifier((OrderedVerifier) fieldValue), 'cast');
            System.assertEquals('Verifier', mocks.setOrderedVerifier((Verifier) null), 'typed null');
            System.assertEquals('clear', mocks.setOrderedVerifier(true, null), 'bare null with typed argument');
        }
    }

    public static String selectVerifier(Verifier value) { return 'static Verifier'; }
    public String selectVerifier(OrderedVerifier value) { return 'instance OrderedVerifier'; }
}
