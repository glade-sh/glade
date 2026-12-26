public virtual class SvjQStateful implements Queueable, Database.Stateful { public virtual void execute(QueueableContext c) { SvjLog.ran('queue'); }  }
