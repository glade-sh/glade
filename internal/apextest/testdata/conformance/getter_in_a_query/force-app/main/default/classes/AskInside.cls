public class AskInside {
    static String word { get { Ask.asked++; if (Ask.mode == 'boom' || (Ask.mode == 'shy' && Ask.asked == 1)) { throw new IllegalArgumentException('ask ' + Ask.asked); } return Ask.mode == 'none' ? null : 'abc'; } }
    static Integer few { get { Ask.asked++; if (Ask.mode == 'boom' || (Ask.mode == 'shy' && Ask.asked == 1)) { throw new IllegalArgumentException('ask ' + Ask.asked); } return Ask.mode == 'none' ? null : 3; } }
    Integer ownFew { get { Ask.asked++; if (Ask.mode == 'boom' || (Ask.mode == 'shy' && Ask.asked == 1)) { throw new IllegalArgumentException('ask ' + Ask.asked); } return Ask.mode == 'none' ? null : 3; } }
    public static Integer unqualifiedWord() { return [SELECT Id FROM Account WHERE Name = :word].size(); }
    public static Integer unqualifiedLimit() { return [SELECT Id FROM Account LIMIT :few].size(); }
    public static Integer unqualifiedFind() { return [FIND :word IN ALL FIELDS RETURNING Account(Id)][0].size(); }
    public Integer ownLimit() { return [SELECT Id FROM Account LIMIT :ownFew].size(); }
    public Integer thisLimit() { return [SELECT Id FROM Account LIMIT :this.ownFew].size(); }
}
