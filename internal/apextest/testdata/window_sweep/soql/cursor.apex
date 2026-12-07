Object cur = Database.getPaginationCursor('SELECT Id FROM Account');
observed = 'ok nonnull ' + String.valueOf(cur);
