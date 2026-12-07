public class TemplateMailRequest {
    public class ConflictException extends Exception {}

    public Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
    public String stage;
    public Boolean conflicts;

    public void configure(String templateValue, String body) {
        stage = 'validate';
        conflicts = templateValue != null && body != null;
        if (conflicts) {
            throw new ConflictException('body and template');
        }
        apply(templateValue, body);
    }

    public void apply(String templateValue, String body) {
        if (body != null) {
            stage = 'setHtmlBody';
            message.setHtmlBody(body);
        }
        if (templateValue != null) {
            stage = 'setTemplateId';
            message.setTemplateId(templateValue);
        }
    }
}
