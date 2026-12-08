@IsTest private class ContentRecordRequiredProbe {
    @IsTest static void missingAttachmentRecord() {
        FeedItem feed = new FeedItem(ParentId = UserInfo.getUserId(), Body = 'Posting');
        insert feed;
        ContentVersion version = new ContentVersion(Title = 'File', PathOnClient = 'file.txt', VersionData = Blob.valueOf('payload'));
        insert version;
        insert new FeedAttachment(FeedEntityId = feed.Id, Type = 'Content', RecordId = version.Id);
        observe(Database.insert(new FeedAttachment(FeedEntityId = feed.Id, Type = 'Content'), false));
    }

    @IsTest static void missingWorkspacePermission() {
        ContentWorkspace workspace = new ContentWorkspace(Name = 'Workspace');
        insert workspace;
        Group member = new Group(Name = 'Library group', Type = 'Regular');
        insert member;
        observeErrors(Database.insert(new ContentWorkspaceMember(ContentWorkspaceId = workspace.Id, MemberId = member.Id), false));
    }

    @IsTest static void clearedWorkspacePermission() {
        ContentWorkspace workspace = new ContentWorkspace(Name = 'Workspace');
        ContentWorkspacePermission permission = new ContentWorkspacePermission(Name = 'Permission');
        insert workspace;
        insert permission;
        Group member = new Group(Name = 'Library group', Type = 'Regular');
        insert member;
        ContentWorkspaceMember membership = new ContentWorkspaceMember(ContentWorkspaceId = workspace.Id, MemberId = member.Id, ContentWorkspacePermissionId = permission.Id);
        insert membership;
        observeErrors(Database.update(new ContentWorkspaceMember(Id = membership.Id, ContentWorkspacePermissionId = null), false));
    }

    @IsTest static void explicitNullWorkspacePermission() {
        ContentWorkspace workspace = new ContentWorkspace(Name = 'Workspace');
        insert workspace;
        Group member = new Group(Name = 'Library group', Type = 'Regular');
        insert member;
        observeErrors(Database.insert(new ContentWorkspaceMember(
            ContentWorkspaceId = workspace.Id, MemberId = member.Id, ContentWorkspacePermissionId = null), false));
    }

    @IsTest(SeeAllData=true) static void organizationGroupWithNullPermission() {
        ContentWorkspace workspace = new ContentWorkspace(Name = 'Workspace');
        insert workspace;
        Group member = [SELECT Id FROM Group WHERE Type = 'Organization' LIMIT 1];
        observeErrors(Database.insert(new ContentWorkspaceMember(
            ContentWorkspaceId = workspace.Id, MemberId = member.Id, ContentWorkspacePermissionId = null), false));
    }

    @IsTest static void queueWithPermission() {
        ContentWorkspace workspace = new ContentWorkspace(Name = 'Workspace');
        insert workspace;
        ContentWorkspacePermission permission = new ContentWorkspacePermission(Name = 'Permission');
        insert permission;
        Group member = new Group(Name = 'Library queue', Type = 'Queue');
        insert member;
        observeErrors(Database.insert(new ContentWorkspaceMember(
            ContentWorkspaceId = workspace.Id, MemberId = member.Id, ContentWorkspacePermissionId = permission.Id), false));
    }

    private static void observeErrors(Database.SaveResult result) {
        List<Object> errors = new List<Object>();
        for (Database.Error err : result.getErrors()) {
            errors.add(new Map<String, Object>{
                'statusCode' => String.valueOf(err.getStatusCode()), 'message' => err.getMessage(), 'fields' => err.getFields()
            });
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(new Map<String, Object>{'errors' => errors}));
    }

    private static void observe(Database.SaveResult result) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            observation.put('fields', err.getFields());
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
