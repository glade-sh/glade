// Owned native action sequence, replayed locally without expected answers.
const modalSelector = '.slds-modal, [role="dialog"], [role="alertdialog"]';
const choiceSelector = '[data-l22-choice]';

function enclosingModal(element, selector) {
 while (element && !element.matches(selector)) {
  element = element.parentElement ?? element.getRootNode().host;
 }
 return element;
}

function armCheckpoint({ control }) {
 const source = control ?? window;
 const eventType = control ? 'click' : 'keydown';

 function onAction(event) {
  if (eventType === 'keydown' && event.key !== 'Escape') return;
  source.removeEventListener(eventType, onAction, true);
  // Queue before the handlers so the checkpoint runs after dispatch, ahead
  // of their removal timers, even when the Playwright driver is paused.
  setTimeout(() => {
   try {
    window.l22ActionResult = { checkpoint: window.l22ObserveDOM() };
   } catch (error) {
    window.l22ActionResult = { error: error.message };
   }
  }, 0);
 }

 source.addEventListener(eventType, onAction, true);
}

async function actionCheckpoint(frame, observation) {
 const result = await frame.waitForFunction(() => window.l22ActionResult, null, { timeout: 3000 });
 const { checkpoint, error } = await result.jsonValue();
 await result.dispose();
 if (error) throw new Error('missed modal action window: ' + error);
 observation.performed = true;
 return { observation, checkpoint };
}

function isActionabilityRefusal(error) {
 return error.name === 'TimeoutError'
  && /not enabled|disabled|intercepts pointer events|does not receive pointer events|not receiving pointer/i.test(error.message);
}

export function hasFollowUp(spec) {
 return spec.operation === 'open_twice' || spec.operation === 'reopen';
}

async function closeWithFollowUp(page, frame, target, operation, observation) {
 // Hold the removal timer while Playwright delivers both browser inputs.
 // The clock leaves Playwright's own actionability checks running.
 // Allow time for Chromium to acknowledge input on a busy host. The
 // follow-up still runs before the removal timer resumes.
 const clickTimeoutMs = 10_000;
 const start = Date.now();
 await page.clock.install({ time: start });
 await page.clock.pauseAt(start + 60_000);
 try {
  const modal = await target.evaluateHandle(enclosingModal, modalSelector);
  await target.click({ timeout: clickTimeoutMs });
  observation.performed = true;

  let next = target;
  if (operation === 'reopen') {
   const choices = frame.locator(choiceSelector);
   // The fixture's reopen hook opens a second modal while the first is closing.
   const count = await choices.count();
   await frame.locator('[data-l22-host] [data-reopen]').evaluate(node => node.click());
   next = await choices.nth(count).elementHandle({ timeout: 2000 });
   if (await choices.count() !== count + 1) throw new Error('reopen produced multiple new close controls');
  }
  if (!await modal.evaluate(node => node?.isConnected)) {
   throw new Error('first modal detached before the follow-up action');
  }
  const nextModal = next === target ? modal : await next.evaluateHandle(enclosingModal, modalSelector);
  const before = await nextModal.evaluate(node => node?.innerText);
  if (before === undefined) throw new Error('follow-up close control is outside a modal');

  const followUp = { ...observation, before, performed: false };
  if (!await next.isEnabled()) {
   followUp.kind = 'action-control-disabled';
  } else {
   try {
    await next.click({ timeout: clickTimeoutMs });
    followUp.performed = true;
   } catch (error) {
    if (!isActionabilityRefusal(error)) throw error;
    followUp.controlObservation = `actionability-refused-within-${clickTimeoutMs}ms`;
   }
  }
  const checkpoint = await frame.evaluate(() => window.l22ObserveDOM());
  return { observation, followUp, checkpoint };
 } finally {
  await page.clock.resume();
 }
}

export default async function overlayAction(page, spec) {
 const req={op:"overlay-action",frame:0,service:spec.service,action:spec.action,typed:spec.typed,observeRefusedDismiss:["r_modal_disable_true_dismiss","r_modal_disable_string_false_dismiss","r_modal_disable_number_dismiss"].includes(spec.id)};
 const safe=s=>String(s||"").replace(/https?:\/\/[^\s"'<>]+/gi,"<URL>");

 if(req.op==='overlay-action' && req.observeRefusedDismiss && req.service==='modal' && req.action==='dismiss'){
  const frame=page.frames()[req.frame];
  const roots=()=>frame.locator('.slds-modal:visible, [role="dialog"]:visible, [role="alertdialog"]:visible');
  const started=Date.now();let root;
  while(Date.now()-started<4000){
   const nodes=roots();if(await nodes.count()){root=nodes.last();break;}
   await new Promise(r=>setTimeout(r,100));
  }
  if(!root)return {observation:{kind:'bounded-no-overlay',appearanceWindowMs:4000,action:req.action,performed:false}};
  const observation={kind:'overlay-observed',appearanceWindowMs:4000,action:req.action,attempted:false,performed:false,before:await root.innerText({timeout:2000})};
  // Preserve the predecessor's native close selector and never force a click.
  const control=frame.locator('button[title="Close"], button[aria-label="Close"], .slds-modal__close, .slds-notify__close button').last();
  const controlStarted=Date.now();
  while(Date.now()-controlStarted<2000 && (!await control.count() || !await control.isVisible()))await new Promise(r=>setTimeout(r,100));
  if(!await control.count() || !await control.isVisible()){
   observation.controlObservation='bounded-no-action-control';observation.controlWindowMs=2000;
  }else{
   observation.attempted=true;
   observation.controlDisabled=!await control.isEnabled();
   if(observation.controlDisabled)observation.controlObservation='disabled';
   else{
    try{await control.click({timeout:3000});observation.performed=true;}
    catch(error){
     // Only native actionability refusal is an answer. Detached contexts,
     // closed pages, network errors and unrelated bridge errors still fail.
     const text=String(error.message||'');
     if(!isActionabilityRefusal(error))throw error;
     observation.actionError={name:error.name,message:safe(text)};
     observation.controlObservation='actionability-refused-within-3000ms';
    }
   }
  }
  const settled=Date.now();let stillOpen=await root.isVisible();
  while(stillOpen && Date.now()-settled<1000){
   await new Promise(r=>setTimeout(r,100));stillOpen=await root.isVisible();
  }
  observation.observationWindowMs=1000;observation.stillOpen=stillOpen;
  observation.kind=stillOpen?(observation.controlObservation==='bounded-no-action-control'?'bounded-no-action-control':'bounded-dismiss-refused'):'dismissed-within-window';
  observation.errorText=stillOpen?(await root.locator('[role="alert"]:visible, .slds-form-element__help:visible, .errorMsg:visible').allTextContents()).map(safe):[];
  if(stillOpen)observation.after=await root.innerText({timeout:2000});
  return {observation};
 }

 if(req.op==='overlay-action'){
  const frame=page.frames()[req.frame];
  const roots=()=>req.service==='toast'?frame.locator('.slds-notify_toast:visible, [role="alert"]:visible').filter({hasText:'L22 Owned'}):frame.locator('.slds-modal:visible, [role="dialog"]:visible, [role="alertdialog"]:visible');
  const started=Date.now();let root;
  while(Date.now()-started<4000){
   const nodes=roots();if(await nodes.count()){root=nodes.last();break;}
   await new Promise(r=>setTimeout(r,100));
  }
  if(!root)return {observation:{kind:'bounded-no-overlay',appearanceWindowMs:4000,action:req.action,performed:false}};
  const before=await root.innerText({timeout:2000});
  const observation={kind:'overlay-observed',appearanceWindowMs:4000,action:req.action,performed:false,before};
  if(req.action==='observe'){
   await new Promise(r=>setTimeout(r,req.service==='toast'?6000:800));
   observation.observationWindowMs=req.service==='toast'?6000:800;
   observation.visibleAfter=await root.isVisible().catch(()=>false);return {observation};
  }
  if(req.action==='escape'){
   await frame.evaluate(armCheckpoint, {});
   await page.keyboard.press('Escape');
   return actionCheckpoint(frame, observation);
  }
  if(req.service==='prompt' && req.typed!==null && req.typed!==undefined){
   const field=root.locator('input:not([type="hidden"]), textarea').first();
   if(!await field.count())return {observation:{...observation,kind:'bounded-no-input',controlWindowMs:0}};
   await field.fill(req.typed,{timeout:2000});observation.typed=req.typed;
  }
  let control;
  if(req.service==='modal' && req.action.startsWith('close_'))control=frame.locator(choiceSelector + ':visible').last();
  else if(req.action==='dismiss')control=(req.service==='modal'?frame:root).locator('button[title="Close"], button[aria-label="Close"], .slds-modal__close, .slds-notify__close button').last();
  else if(req.action==='choice')control=root.getByRole('link',{name:'Owned choice',exact:true});
  else if(req.action==='cancel')control=root.getByRole('button',{name:/^Cancel$/i});
  else control=root.getByRole('button',{name:/^(OK|Okay|Confirm)$/i});
  const controlStarted=Date.now();
  while(Date.now()-controlStarted<2000 && (!await control.count() || !await control.last().isVisible()))await new Promise(r=>setTimeout(r,100));
  if(!await control.count() || !await control.last().isVisible())return {observation:{...observation,kind:'bounded-no-action-control',controlWindowMs:2000}};
  if(!await control.last().isEnabled())return {observation:{...observation,kind:'action-control-disabled'}};
  const button = control.last();
  if (['modal', 'alert', 'confirm', 'prompt'].includes(req.service)) {
   const target = await button.elementHandle({ timeout: 3000 });
   if (hasFollowUp(spec)) return closeWithFollowUp(page, frame, target, spec.operation, observation);
   await frame.evaluate(armCheckpoint, { control: target });
   await target.click({ timeout: 3000 });
   return actionCheckpoint(frame, observation);
  }
  await button.click({timeout:3000});observation.performed=true;
  if(req.action==='choice')observation.choiceHash=await frame.evaluate(()=>location.hash);
  return {observation};
 }
}
