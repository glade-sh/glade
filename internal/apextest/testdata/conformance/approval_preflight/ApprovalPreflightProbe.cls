public class ApprovalPreflightProbe {
    public class Check {
        public Boolean valid;
        public String directive;
    }
    public static Check preflight(String targetMode) {
        Check answer = new Check();
        answer.valid = targetMode == 'Owner';
        answer.directive = answer.valid ? '' : 'Select Owner as the target mode.';
        return answer;
    }
}
