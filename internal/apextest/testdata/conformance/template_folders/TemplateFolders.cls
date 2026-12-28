@IsTest private class TemplateFolders {
    static EmailTemplate blank(String key) {
        return new EmailTemplate(Name='Sample',DeveloperName=key,TemplateType='text');
    }
    @IsTest static void folders() {
        EmailTemplate explicitNull = blank('First_Template');
        explicitNull.FolderId = null;
        EmailTemplate privateFolder = blank('First_Template');
        privateFolder.FolderId = UserInfo.getUserId();
        EmailTemplate other = blank('Other_Template');
        other.FolderId = UserInfo.getUserId();
        List<String> replies = new List<String>();
        for (Database.SaveResult result : Database.insert(new List<EmailTemplate>{explicitNull,privateFolder,blank('Missing_Folder'),other},false)) {
            if (result.isSuccess()) replies.add('OK');
            else {
                Database.Error err = result.getErrors()[0];
                replies.add(err.getStatusCode()+':'+err.getMessage()+':'+err.getFields());
            }
        }
        System.assert(false,String.join(replies,';'));
    }
}
