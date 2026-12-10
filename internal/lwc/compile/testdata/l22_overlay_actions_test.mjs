import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import overlayAction from './l22_overlay_actions.mjs';

const [playwright, executablePath] = process.argv.slice(2);
const { chromium } = createRequire(import.meta.url)(playwright);
const browser = await chromium.launch({ executablePath: executablePath || undefined });

try {
 for (const operation of ['open_twice', 'reopen']) {
  for (const refusal of ['aria-disabled', 'intercepted', 'none']) {
   const page = await browser.newPage();
   try {
    await page.setContent(`
     <div data-l22-host><button data-reopen>Reopen</button></div>
     <script>
      const reopen = '${operation}' === 'reopen';
      const queueBrowserTask = window.setTimeout.bind(window);
      let afterFirstClose;
      window.clicks = [];
      window.l22ObserveDOM = () => ({
       clicks: [...clicks],
       closing: Array.from(document.querySelectorAll('[role="dialog"]'), modal => modal.hasAttribute('data-closing')),
      });
      function addModal() {
       const modal = document.createElement('div');
       modal.setAttribute('role', 'dialog');
       const button = document.createElement('button');
       button.setAttribute('data-l22-choice', '');
       button.textContent = 'Close';
       const followUp = clicks.length > 0;
       if (followUp) button.style.marginLeft = '120px';
       modal.append(button);
       document.body.append(modal);
       function refuse() {
        if ('${refusal}' === 'aria-disabled') button.setAttribute('aria-disabled', 'true');
        if ('${refusal}' === 'intercepted') {
         const blocker = document.createElement('div');
         const { left, top, width, height } = button.getBoundingClientRect();
         Object.assign(blocker.style, { position: 'fixed', zIndex: 10,
          left: left + 'px', top: top + 'px', width: width + 'px', height: height + 'px' });
         document.body.append(blocker);
        }
       }
       if (followUp) refuse();
       button.addEventListener('click', event => {
        clicks.push(event.isTrusted);
        const firstClose = clicks.length === 1;
        modal.setAttribute('data-closing', '');
        if (firstClose && !reopen) refuse();
        if (firstClose && reopen) {
         // Make the first removal due on the next timer task. The reopen
         // handler waits for a browser task queued after that removal would run.
         setTimeout(() => modal.remove(), 0);
         afterFirstClose = new Promise(resolve => queueBrowserTask(resolve, 0));
        } else {
         setTimeout(() => modal.remove(), 250);
        }
       });
      }
      document.querySelector('[data-reopen]').onclick = async () => {
       await afterFirstClose;
       addModal();
      };
      addModal();
     </script>`);
    const result = await overlayAction(page, { service: 'modal', action: 'close_string', operation });
    const performed = refusal === 'none';
    assert.equal(result.observation.performed, true, operation);
    assert.equal(result.followUp?.performed, performed, operation + ' ' + refusal);
    assert.deepEqual(result.checkpoint.clicks, performed ? [true, true] : [true], operation + ' ' + refusal);
    if (operation === 'reopen') {
     assert.deepEqual(result.checkpoint.closing, [true, performed], operation + ' ' + refusal);
     await page.waitForFunction(remaining => document.querySelectorAll('[role="dialog"]').length === remaining,
      performed ? 0 : 1);
    }
   } finally {
    await page.close();
   }
  }
 }
} finally {
 await browser.close();
}
