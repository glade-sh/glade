Object r;
r = Formula.builder().withType(Account.class).withReturnType(FormulaEval.FormulaReturnType.STRING).withFormula('{!Name} / {!Website}').parseAsTemplate(true).build().evaluate(new Account(Name='A',Website='B'));
observed = String.valueOf(r);
