Map<String,Schema.SObjectType> m=Schema.getGlobalDescribe();
observed = 'KA_IGBL|' + String.valueOf(m.get('KnowledgeArticle').getDescribe().fields.getMap().containsKey('IsGeneratedByLlm'));
observed += '|KAV_LLM|' + String.valueOf(m.get('KnowledgeArticleVersion').getDescribe().fields.getMap().containsKey('LargeLanguageModel'));
try {
  List<SObject> rows = Database.query('SELECT LargeLanguageModel FROM KnowledgeArticleVersion LIMIT 1');
  observed += '|QOK|ROWS=' + rows.size();
} catch (System.QueryException e) {
  observed += '|EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage());
}
