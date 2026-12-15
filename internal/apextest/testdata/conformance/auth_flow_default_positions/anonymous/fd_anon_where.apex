List<AuthProvider> rows = [
    SELECT Id
    FROM AuthProvider
    WHERE FlowDefaultProfileId = null
    LIMIT 1
];
