class G2Crown { public virtual void visit() {} }
class G2Tiara extends G2Crown { override void visit() {} }
System.debug('after override');
