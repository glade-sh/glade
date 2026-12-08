@IsTest private class PaginationProbe { @IsTest static void probe() { Object cur = Database.getPaginationCursor('SELECT Id FROM Account'); System.assert(false, 'PAG_OBS|nonnull='+(cur != null)); } }
