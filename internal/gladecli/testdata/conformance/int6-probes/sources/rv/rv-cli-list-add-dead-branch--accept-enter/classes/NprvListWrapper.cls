public class NprvListWrapper {
    public static Integer invoke(Boolean takeBranch) {
        if (takeBranch) {
            System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-list-add-dead-branch|branch');
            return NprvListLeaf.invoke();
        }
        return -1;
    }
}
