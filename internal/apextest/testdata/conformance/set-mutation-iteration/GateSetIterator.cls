@IsTest private class GateSetIterator {

@IsTest static void probe() {
Set<String> values = new Set<String>{'a','b'}; try { for(String item : values) { values.remove(item); } } catch(Exception e) { System.assert(false,'MUTATION|'+e.getTypeName()); } System.assert(false,'MUTATION|size='+values.size());
}
}
