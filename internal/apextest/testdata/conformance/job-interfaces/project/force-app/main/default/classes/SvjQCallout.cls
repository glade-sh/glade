public virtual class SvjQCallout implements Queueable, Database.AllowsCallouts { public virtual void execute(QueueableContext c) { SvjLog.ran('queue'); }  }
