public virtual class SvjQOwn implements Queueable, SvjOwn { public virtual void execute(QueueableContext c) { SvjLog.ran('queue'); } public virtual void own() { }  }
