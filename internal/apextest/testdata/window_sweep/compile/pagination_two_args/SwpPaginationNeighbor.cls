public class SwpPaginationNeighbor {
  public static Object run() {
    return Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE);
  }
}
