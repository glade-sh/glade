String expr = '"' + 'a'.repeat(1899) + '" & "' + 'b'.repeat(1899) + '"';
Map<String,Object> row = new Map<String,Object>{'n' => expr.length()};
try {
    FormulaEval.FormulaBuilder builder = Formula.builder()
        .withType(Account.class)
        .withReturnType(FormulaEval.FormulaReturnType.STRING)
        .withFormula(expr);
    FormulaEval.FormulaInstance formula = builder.build();
    Object value = formula.evaluate(new Account());
    row.put('z', value == null);
    if (value == null) {
        row.put('v', null);
    } else {
        String s = (String) value;
        row.put('v', s.length());
        row.put('f', s.substring(0, 1));
        row.put('l', s.substring(s.length() - 1));
    }
} catch (Exception e) {
    row.put('e', e.getTypeName() + ': ' + e.getMessage());
}
System.debug('CAPTURE|evalLength|' + JSON.serialize(row));
