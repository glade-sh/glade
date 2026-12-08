public class SwpKnowledgeLlm {
  public static List<KnowledgeArticleVersion> probe() {
    return [SELECT LargeLanguageModel FROM KnowledgeArticleVersion LIMIT 1];
  }
}
