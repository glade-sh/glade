public virtual class SvjQInstall implements Queueable, InstallHandler { public virtual void execute(QueueableContext c) { SvjLog.ran('queue'); } public virtual void onInstall(InstallContext c) { }  }
