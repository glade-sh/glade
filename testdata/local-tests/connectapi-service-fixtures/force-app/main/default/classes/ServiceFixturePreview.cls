public class ServiceFixturePreview {
    @AuraEnabled
    public static String renderPrompt(String language) {
        ConnectApi.EinsteinPromptTemplateGenerationsInput input =
            new ConnectApi.EinsteinPromptTemplateGenerationsInput();
        input.outputLanguage = language;
        ConnectApi.EinsteinPromptTemplateGenerationsRepresentation response =
            ConnectApi.EinsteinLLM.generateMessagesForPromptTemplate('LocalGreeting', input);
        ConnectApi.EinsteinLLMGenerationItemOutput item = response.generations[0];
        return item.text;
    }

    @AuraEnabled
    public static String renderVersionedPrompt(String language) {
        ConnectApi.EinsteinPromptTemplateGenerationsInput input =
            new ConnectApi.EinsteinPromptTemplateGenerationsInput();
        input.outputLanguage = language;
        ConnectApi.EinsteinPromptTemplateGenerationsRepresentation response =
            ConnectApi.EinsteinLLM.generateMessagesForPromptTemplate('LocalGreeting', null, input);
        return response.generations[0].text;
    }

    @AuraEnabled
    public static String renderContent(String language) {
        ConnectApi.ManagedContentVersionCollection response = ConnectApi.ManagedContent.getManagedContentByContentKeys(
            null, new List<String>{'welcome'}, 0, 10, language, 'news', false
        );
        if (response.items.isEmpty()) {
            return 'No content.';
        }
        ConnectApi.ManagedContentVersion item = response.items[0];
        return item.title + ' (' + item.language + ')';
    }

    public String getPreview() {
        return renderContent('fr');
    }
}
