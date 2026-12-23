public class GridFacetJob implements Queueable { public void execute(QueueableContext c) { GridFacets.last=GridFacets.typed(); } }
