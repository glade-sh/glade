Map<String,Schema.SObjectType> m=Schema.getGlobalDescribe();
observed = 'NRD|' + String.valueOf(m.get('KnowledgeArticleVersion').getDescribe().fields.getMap().containsKey('NextReviewDate'));
try {
  List<SObject> rows = Database.query('SELECT NextReviewDate FROM KnowledgeArticleVersion LIMIT 1');
  observed += '|QOK|ROWS=' + rows.size();
} catch (System.QueryException e) {
  observed += '|EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage());
}
