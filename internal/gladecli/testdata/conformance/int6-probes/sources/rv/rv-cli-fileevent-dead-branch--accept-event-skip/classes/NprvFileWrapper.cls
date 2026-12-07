public class NprvFileWrapper {
    public static Integer invoke(Boolean takeBranch) {
        if (takeBranch) {
            System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-fileevent-dead-branch|branch');
            return NprvFileLeaf.invoke();
        }
        return -1;
    }
}
