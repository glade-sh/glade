public class SwpKnowledgeNextReview {
  public static List<KnowledgeArticleVersion> probe() {
    return [SELECT NextReviewDate FROM KnowledgeArticleVersion LIMIT 1];
  }
}
