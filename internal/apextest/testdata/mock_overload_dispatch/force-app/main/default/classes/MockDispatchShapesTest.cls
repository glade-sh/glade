@IsTest
private class MockDispatchShapesTest {
    @IsTest
    static void visitsThroughInterfaceAndClass() {
        MockDispatchShapes.RecordingVisitor concrete = new MockDispatchShapes.RecordingVisitor();
        MockDispatchShapes.Visitor v = concrete;
        MockDispatchShapes.A first = new MockDispatchShapes.A();
        MockDispatchShapes.B second = new MockDispatchShapes.B();
        Object boxed = first;
        MockDispatchShapes.ChildOfA child = new MockDispatchShapes.ChildOfA();

        System.assertEquals('A', v.visit(first), 'interface A');
        System.assertEquals('B', v.visit(second), 'interface B');
        System.assertEquals('Object', v.visit(boxed), 'interface Object');
        System.assertEquals('A', concrete.visit(first), 'class A');
        System.assertEquals('B', concrete.visit(second), 'class B');
        System.assertEquals('Object', concrete.visit(boxed), 'class Object');
        System.assertEquals('A', v.visit(child), 'interface excludes concrete-only overload');
        System.assertEquals('ChildOfA', concrete.visit(child), 'class includes concrete-only overload');
        System.assertEquals('A', first.accept(v), 'inner class this A');
        System.assertEquals('B', second.accept(v), 'inner class this B');
    }

    @IsTest
    static void installsVerifierFromInnerClass() {
        MockDispatchShapes.Mocks mocks = new MockDispatchShapes.Mocks();
        MockDispatchShapes.InOrder order = new MockDispatchShapes.InOrder();
        order.install(mocks, true);
        order.install(mocks, false);
        MockDispatchShapes.BaseVerifier baseView = order;
        System.assertEquals('in order', baseView.register(mocks), 'this in an override called through the base class');

        MockDispatchShapes.OrderedVerifier concrete = new MockDispatchShapes.OrderedVerifier();
        MockDispatchShapes.Verifier contract = concrete;
        Object boxed = concrete;
        System.assertEquals('OrderedVerifier', mocks.setOrderedVerifier(concrete), 'concrete variable');
        System.assertEquals('Verifier', mocks.setOrderedVerifier(contract), 'interface variable');
        System.assertEquals('Object', mocks.setOrderedVerifier(boxed), 'Object variable');
        System.assertEquals('ordered', mocks.onlyVerifier(concrete), 'interface inherited from superclass');
    }

    @IsTest
    static void installsCollectionsFromTestClass() {
        MockDispatchShapes.Mocks mocks = new MockDispatchShapes.Mocks();
        MockDispatchShapes.Verifier value = new MockDispatchShapes.OrderedVerifier();
        List<MockDispatchShapes.Verifier> ordered = new List<MockDispatchShapes.Verifier>{value};
        Map<String, MockDispatchShapes.Verifier> named = new Map<String, MockDispatchShapes.Verifier>{'first' => value};
        System.assertEquals('List', mocks.setOrderedVerifier(ordered));
        System.assertEquals('Map', mocks.setOrderedVerifier(named));

        Id idKey = '001000000000001';
        String stringKey = '001000000000001';
        System.assertEquals('Id', mocks.clearVerifier(idKey, null), 'Id key decides with bare null');
        System.assertEquals('String', mocks.clearVerifier(stringKey, null), 'String key decides with bare null');
    }

    @IsTest
    static void selectsReceiverMode() {
        // The instance overload is a better type match for this argument.
        MockDispatchShapes.OrderedVerifier value = new MockDispatchShapes.OrderedVerifier();
        MockDispatchShapes receiver = new MockDispatchShapes();
        System.assertEquals('static Verifier', MockDispatchShapes.selectVerifier(value));
        System.assertEquals('instance OrderedVerifier', receiver.selectVerifier(value));
    }
}
