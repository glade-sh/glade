trigger MarkRelationAccount on AccountContactRelation (after insert) {
    RelationAccountMarker.mark(Trigger.new);
}
