DataWeave.Script script = DataWeave.Script.createScript('identity');
try {
    script.execute(new Map<String,Object>{'payload' => new Map<String,Object>{'a' => 42}}).getValue();
    Assert.fail('Expected the Apex writer to reject the input map');
} catch (DataWeaveScriptException e) {
    Assert.areEqual('Invalid type: "Map_Wrapper", while writing application/apex at payload.', e.getMessage());
}
for (Object input : new List<Object>{new List<Integer>{42}, new List<String>{'x'}, new List<Integer>(), new Set<Integer>{42}}) {
    Object value = script.execute(new Map<String,Object>{'payload' => input}).getValue();
    Assert.isTrue(value instanceof List<Object>);
    Assert.isFalse(value instanceof List<Integer>);
    Assert.isFalse(value instanceof List<Decimal>);
    Assert.isFalse(value instanceof List<String>);
    List<Object> values = (List<Object>)value;
    if (input instanceof List<String>) {
        Assert.areEqual('x', values[0]);
    } else if (!values.isEmpty()) {
        Assert.isTrue(values[0] instanceof Decimal);
        Assert.areEqual(42, values[0]);
    } else {
        Assert.areEqual(0, ((List<Integer>)input).size());
    }
}
