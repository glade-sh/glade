// Utility class at the case API; runs the child GROUP BY and FOR UPDATE queries.
public without sharing class CL4ClauseUtil {
 public static String run(String q, Id pid){ String o; try{ List<SObject> rows=Database.query(q); o='rows '+rows.size(); }catch(Exception e){o=CLProbeUtil.fmt(e);} return o; }
}
