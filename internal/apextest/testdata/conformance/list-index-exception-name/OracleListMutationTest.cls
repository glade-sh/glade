@IsTest private class OracleListMutationTest {
    @IsTest static void pre() { List<Integer> values = new List<Integer>{1}; --values[1]; }
    @IsTest static void post() { List<Integer> values = new List<Integer>{1}; values[1]--; }
}
