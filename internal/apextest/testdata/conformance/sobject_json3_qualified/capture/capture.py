import subprocess, os, json, html, pathlib, sys
base=pathlib.Path(__file__).resolve().parent.parent
project=base/'project'
env=dict(os.environ, SF_USE_GENERIC_UNIX_KEYCHAIN='true')
org=os.environ['CAPTURE_ORG']
def sf(args, allow_failure=False):
 p=subprocess.run(['sf',*args,'--json'],cwd=project,env=env,capture_output=True,text=True)
 try: d=json.loads(p.stdout)
 except ValueError: raise RuntimeError('invalid sf JSON')
 if d.get('status') and not allow_failure: raise RuntimeError(str(d.get('message'))+' '+str(d.get('result',{}).get('details',{}).get('componentFailures',[])))
 return d.get('result',{})
shapes=['qualifiedAccount','qualifiedOpportunity','qualifiedTask','statusTask','statusOrder','statusContract','parentOpportunity','semiIndustry','semiStage','semiMissing']
test=project/'classes/QualifiedLabelCaptureTest.cls'
meta=project/'classes/QualifiedLabelCaptureTest.cls-meta.xml'
probe=project/'classes/QualifiedLabelProbe.cls-meta.xml'
test.write_text('@IsTest private class QualifiedLabelCaptureTest {\n'+''.join("@IsTest static void row%d() { System.assert(false,'QUALIFIED_LABEL|%s|'+JSON.serialize(QualifiedLabelProbe.observe().get('%s'))); }\n"%(i,s,s) for i,s in enumerate(shapes))+'}\n')
apis=['62.0','67.0']
allrows=[]
try:
 for api in apis:
  xml='<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>'+api+'</apiVersion><status>Active</status></ApexClass>\n'
  probe.write_text(xml); meta.write_text(xml)
  sf(['project','deploy','start','-o',org,'-d','classes/QualifiedLabelProbe.cls','-d',str(test),'--api-version',api,'-w','10'])
  out=sf(['apex','run','-o',org,'--api-version',api,'-f',str(base/'capture/routes.apex')])
  if not out.get('success'): raise RuntimeError('anonymous execution: '+str(out.get('exceptionMessage')))
  found={}
  for line in html.unescape(out.get('logs','')).splitlines():
   if 'USER_DEBUG' in line and 'QUALIFIED_LABEL|' in line:
    s,v=line.split('QUALIFIED_LABEL|',1)[1].split('|',1); found[s]=json.loads(v)['value']
  if set(found)!=set(shapes): raise RuntimeError('anonymous incomplete '+str(found))
  for s in shapes: allrows.append((api,'anonymous',s,'value',found[s]))
  out=sf(['apex','run','test','-o',org,'--api-version',api,'--class-names','QualifiedLabelCaptureTest','--synchronous','--result-format','json','--wait','15'],True)
  found={}
  for t in out.get('tests',[]):
   msg=html.unescape(t.get('Message') or '')
   if 'QUALIFIED_LABEL|' in msg:
    s,v=msg.split('QUALIFIED_LABEL|',1)[1].split('|',1); found[s]=json.loads(v)['value']
  if set(found)!=set(shapes): raise RuntimeError('named incomplete '+str(found))
  for s in shapes: allrows.append((api,'isTest',s,'value',found[s]))
  print(api,'captured',len(found),'named and anonymous shapes',flush=True)
 output=base/'org.tsv'
 rows=''.join('\t'.join(row[:4])+'\t'+json.dumps(row[4],ensure_ascii=False)+'\n' for row in allrows)
 if output.exists():
  with output.open(newline='') as previous:
   next(previous, None)
   rows+=''.join(line for line in previous if line.partition('\t')[0] not in apis)
 output.write_text('api\troute\tshape\toperation\tvalue\n'+rows)
finally:
 test.unlink(missing_ok=True); meta.unlink(missing_ok=True)
 probe.write_text('<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>\n')
